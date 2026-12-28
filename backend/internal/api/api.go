// Package api is the JSON API of the CSMS, for the web site and for other
// programs. openapi.yaml is its contract.
//
// A call needs a permission, which openapi.yaml names. A browser sends the
// cookie of its login, and another program sends an access token. Every call
// that changes something goes to the audit log, before it runs.
//
// The API keeps the sites, the tokens, the sessions and the audit log in
// PostgreSQL. It asks the OCPP engine for the stations and sends it the
// commands, and it asks Keycloak for the users.
package api

import (
	"context"
	"database/sql"
	_ "embed" // the contract
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/evcorehq/evcore/backend/internal/audit"
	"github.com/evcorehq/evcore/backend/internal/keycloak"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/station"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/reference-csms/commandapi"
	"google.golang.org/grpc"
)

// Prefix is the path that every call starts with.
const Prefix = "/api/v1"

// auditTimeout bounds the last write of a change, which also happens when the
// caller went away.
const auditTimeout = 5 * time.Second

//go:embed openapi.yaml
var contract []byte

// Users says who sends a request.
type Users interface {
	// User returns the user with their permissions, or
	// [signin.ErrSignedOut].
	User(request *http.Request) (user.User, error)
}

type handler struct {
	users        Users
	stations     *station.Directory
	sites        *postgres.Sites
	tokens       *postgres.Tokens
	sessions     *postgres.Sessions
	audit        *postgres.Audit
	certificates *postgres.Certificates
	roles        *postgres.Roles
	logins       *postgres.Logins
	// directory is nil when another provider signs the users in.
	directory *keycloak.Directory
	commands  http.Handler
	logger    *slog.Logger
}

// NewHandler answers the paths under [Prefix]. It keeps its data in conn, and
// reaches the OCPP engine through engine. directory is nil when another
// provider signs the users in: then the calls for the users only say so.
func NewHandler(
	users Users, directory *keycloak.Directory, conn *sql.DB,
	engine grpc.ClientConnInterface, logger *slog.Logger,
) http.Handler {
	calls := &handler{
		users:        users,
		stations:     station.NewDirectory(engine),
		sites:        postgres.NewSites(conn),
		tokens:       postgres.NewTokens(conn),
		sessions:     postgres.NewSessions(conn),
		audit:        postgres.NewAudit(conn),
		certificates: postgres.NewCertificates(conn),
		roles:        postgres.NewRoles(conn),
		logins:       postgres.NewLogins(conn),
		directory:    directory,
		commands:     http.StripPrefix(Prefix, commandapi.NewHandler(engine)),
		logger:       logger,
	}
	mux := http.NewServeMux()

	for _, called := range calls.operations() {
		method, path, _ := strings.Cut(called.route, " ")
		mux.Handle(method+" "+Prefix+path, calls.allow(called))
	}

	mux.HandleFunc("GET "+Prefix+"/openapi.yaml", sendContract)
	mux.HandleFunc("/", func(writer http.ResponseWriter, _ *http.Request) {
		writeError(writer, http.StatusNotFound, "there is no such call")
	})

	return mux
}

// allow runs the operation for a user that may do it.
func (h *handler) allow(called operation) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		writer.Header().Set("Cache-Control", "no-store")

		found, err := h.users.User(request)
		if err != nil {
			h.fail(writer, request, err)

			return
		}

		needed := called.needs(request)
		if !found.Permissions.Include(needed) {
			writeError(writer, http.StatusForbidden,
				"this needs the permission "+string(needed))

			return
		}

		request = withCaller(request, found)

		if !called.changes() {
			called.handler.ServeHTTP(writer, request)

			return
		}

		h.record(writer, request, called, found)
	})
}

// record runs a change with an entry in the audit log. Without the entry,
// there is no change.
func (h *handler) record(
	writer http.ResponseWriter, request *http.Request, called operation,
	caller user.User,
) {
	target := strings.TrimPrefix(request.URL.EscapedPath(), Prefix)

	entryID, err := h.audit.Begin(request.Context(), audit.Change{
		Operation: called.name, Target: target, User: caller,
	})
	if err != nil {
		h.fail(writer, request, err)

		return
	}

	seen := &recorder{ResponseWriter: writer, status: http.StatusOK}
	called.handler.ServeHTTP(seen, request)

	// A new thing gets its path only now.
	location := seen.Header().Get(locationHeader)
	if location != "" {
		target = strings.TrimPrefix(location, Prefix)
	}

	ctx, cancel := context.WithTimeout(
		context.WithoutCancel(request.Context()), auditTimeout,
	)
	defer cancel()

	err = h.audit.Finish(ctx, entryID, target, seen.status)
	if err != nil {
		h.logger.ErrorContext(ctx, "the audit log misses an answer",
			slog.Int64("entry", entryID), slog.Int("status", seen.status),
			slog.Any(errorField, err))
	}
}

// recorder keeps the status of an answer.
type recorder struct {
	http.ResponseWriter

	status int
}

// WriteHeader sends the status and keeps it.
func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// sendContract answers with the contract. It is public, as the source is.
func sendContract(writer http.ResponseWriter, _ *http.Request) {
	writer.Header().Set(contentType, "application/yaml")

	_, _ = writer.Write(contract)
}
