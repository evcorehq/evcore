package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/site"
	"github.com/evcorehq/evcore/backend/internal/token"
	"github.com/evcorehq/evcore/backend/internal/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	contentType    = "Content-Type"
	locationHeader = "Location"
	// errorField is the name of an error in an answer and in the log.
	errorField = "error"
)

// errBadRequest reports a request that breaks the contract.
var errBadRequest = errors.New("invalid request")

// answer is what a call returns.
type answer struct {
	// body is the JSON of the answer. Nil means none.
	body any
	// location is the path of what the call made, if any.
	location string
	status   int
}

// done is the answer of a call that has nothing to tell.
func done() answer {
	return answer{body: nil, location: "", status: http.StatusNoContent}
}

// found answers with body.
func found(body any) answer {
	return answer{body: body, location: "", status: http.StatusOK}
}

// created answers with something new, and its path after [Prefix].
func created(body any, path string) answer {
	return answer{
		body: body, location: Prefix + path, status: http.StatusCreated,
	}
}

// answer writes what call returns.
func (h *handler) answer(
	call func(request *http.Request) (answer, error),
) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		request.Body = http.MaxBytesReader(writer, request.Body, maxBody)

		result, err := call(request)
		if err != nil {
			h.fail(writer, request, err)

			return
		}

		if result.location != "" {
			writer.Header().Set(locationHeader, result.location)
		}

		if result.body == nil {
			writer.WriteHeader(result.status)

			return
		}

		writeJSON(writer, result.status, result.body)
	})
}

// fail answers with the status and the message for err. It logs an error that
// the caller cannot do anything about.
func (h *handler) fail(
	writer http.ResponseWriter, request *http.Request, err error,
) {
	code, message := explain(err)

	if code == http.StatusUnauthorized {
		writer.Header().Set("WWW-Authenticate", "Bearer")
	}

	if code >= http.StatusInternalServerError {
		h.logger.ErrorContext(request.Context(), "a call failed",
			slog.String("path", request.URL.Path), slog.Any(errorField, err))
	}

	writeError(writer, code, message)
}

// explain returns the status and the message of an error.
func explain(err error) (int, string) {
	engine, ok := errors.AsType[interface {
		error
		GRPCStatus() *status.Status
	}](err)
	if ok {
		return explainEngine(engine.GRPCStatus())
	}

	switch {
	case errors.Is(err, signin.ErrSignedOut):
		return http.StatusUnauthorized, "nobody is signed in"
	case errors.Is(err, user.ErrForbidden):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, user.ErrConflict):
		return http.StatusConflict, err.Error()
	case errors.Is(err, token.ErrNotFound), errors.Is(err, site.ErrNotFound),
		errors.Is(err, user.ErrNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, errBadRequest), errors.Is(err, site.ErrInvalid),
		errors.Is(err, token.ErrInvalidID), errors.Is(err, user.ErrInvalid):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusServiceUnavailable,
			"the CSMS cannot answer now; its log has the reason"
	}
}

// explainEngine returns the status and the message of an error of the engine.
func explainEngine(refusal *status.Status) (int, string) {
	//nolint:exhaustive // the engine uses no other one
	switch refusal.Code() {
	case codes.InvalidArgument:
		return http.StatusBadRequest, refusal.Message()
	case codes.NotFound:
		return http.StatusNotFound, refusal.Message()
	case codes.AlreadyExists, codes.FailedPrecondition:
		return http.StatusConflict, refusal.Message()
	case codes.Unavailable:
		return http.StatusServiceUnavailable, "the engine is away"
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout, "the engine did not answer in time"
	default:
		return http.StatusBadGateway,
			"the engine failed; the log has the reason"
	}
}

// errorOf is an error in the log.
func errorOf(err error) slog.Attr {
	return slog.Any(errorField, err)
}

func writeError(writer http.ResponseWriter, code int, message string) {
	writeJSON(writer, code, map[string]string{errorField: message})
}

// writeJSON answers with body. A caller that went away needs no answer.
func writeJSON(writer http.ResponseWriter, code int, body any) {
	writer.Header().Set(contentType, "application/json")
	writer.WriteHeader(code)

	_ = json.NewEncoder(writer).Encode(body) //nolint:errchkjson // no reader
}
