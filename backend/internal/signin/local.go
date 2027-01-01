package signin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/evcorehq/evcore/backend/internal/password"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	// confirmEvery is how long a login counts without a look at the account.
	// A change of the account ends it sooner.
	confirmEvery = 5 * time.Minute
	// idleTime ends a login that nobody uses, and loginTime ends each one.
	idleTime  = 30 * time.Minute
	loginTime = 10 * time.Hour
	// maxCredentials is the size of the largest body, in bytes.
	maxCredentials = 8 << 10
	// maxHashes bounds the memory that the sign-ins use together.
	maxHashes = 4
)

var (
	errWrongPassword = errors.New("the name or the password is wrong")
	errMustChange    = errors.New("the user has to choose a password")
	errCredentials   = errors.New("the request needs a name and a password")
	errSamePassword  = fmt.Errorf(
		"%w: this one is the old one", password.ErrWeak,
	)
)

// local signs the users in with their passwords.
type local struct {
	accounts Accounts
	now      func() time.Time
	// hashing has a place for each password that is checked at the same time.
	hashing chan struct{}
}

func newLocal(accounts Accounts, now func() time.Time) *local {
	return &local{
		accounts: accounts, now: now,
		hashing: make(chan struct{}, maxHashes),
	}
}

// credentials are what the sign-in page sends.
type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	// NewPassword replaces the password, if it is not empty.
	NewPassword string `json:"newPassword"`
}

// refusal is the answer when there is no login.
type refusal struct {
	// Error is a sentence for the user.
	Error string `json:"error"`
	// ChoosePassword asks for a new password, next to the old one.
	ChoosePassword bool `json:"choosePassword"`
	status         int
}

func (l *local) register(mux *http.ServeMux, service *Service) {
	mux.HandleFunc("POST "+startPath, func(
		writer http.ResponseWriter, request *http.Request,
	) {
		writer.Header().Set("Cache-Control", "no-store")

		// The cookie is for the public address. With TLS, a browser refuses
		// it elsewhere.
		_, host, _ := strings.Cut(service.publicURL, "://")
		if request.Host != host {
			refusal{
				Error:          "Open " + service.publicURL + " to sign in.",
				ChoosePassword: false, status: http.StatusMisdirectedRequest,
			}.send(writer)

			return
		}

		err := l.signIn(writer, request, service)
		if err != nil {
			service.logger.WarnContext(request.Context(), "a sign-in failed",
				slog.Any(errorField, err))
			refusalOf(err).send(writer)

			return
		}

		writer.WriteHeader(http.StatusNoContent)
	})
}

func (r refusal) send(writer http.ResponseWriter) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(r.status)

	_ = json.NewEncoder(writer).Encode(r) //nolint:errchkjson // no reader
}

// refusalOf returns what the user can know about err.
func refusalOf(err error) refusal {
	switch {
	case errors.Is(err, errWrongPassword):
		return refusal{
			Error: "The name or the password is wrong. After five wrong " +
				"passwords, wait some minutes.",
			ChoosePassword: false, status: http.StatusForbidden,
		}
	case errors.Is(err, errMustChange):
		return refusal{
			Error:          "Choose a password that only you know.",
			ChoosePassword: true, status: http.StatusForbidden,
		}
	case errors.Is(err, password.ErrWeak):
		return refusal{
			Error:          "Please " + err.Error() + ".",
			ChoosePassword: true, status: http.StatusBadRequest,
		}
	case errors.Is(err, errCredentials):
		return refusal{
			Error: "Enter a name and a password.", ChoosePassword: false,
			status: http.StatusBadRequest,
		}
	default:
		return refusal{
			Error: "EVCore cannot sign you in now. The log of evcore-csms " +
				"has the reason.",
			ChoosePassword: false, status: http.StatusServiceUnavailable,
		}
	}
}

// signIn checks the credentials in the request, and gives the browser a login.
func (l *local) signIn(
	writer http.ResponseWriter, request *http.Request, service *Service,
) error {
	var given credentials

	err := json.NewDecoder(
		http.MaxBytesReader(writer, request.Body, maxCredentials),
	).Decode(&given)
	if err != nil {
		return fmt.Errorf("%w: %w", errCredentials, err)
	}

	found, err := l.check(request.Context(), given)
	if err != nil {
		return err
	}

	now := l.now()

	return service.open(writer, request, Login{
		CheckedUntil: now.Add(confirmEvery), ExpiresAt: now.Add(loginTime),
		User: found, RefreshToken: "", IDToken: "",
	})
}

// check returns the user with the credentials, after the change of the
// password that they ask for.
func (l *local) check(
	ctx context.Context, given credentials,
) (user.User, error) {
	err := given.checkNewPassword()
	if err != nil {
		return user.User{}, err
	}

	attempt, err := l.verify(ctx, given)
	if err != nil {
		return user.User{}, err
	}

	if given.NewPassword != "" {
		return attempt.User, l.change(ctx, attempt, given.NewPassword)
	}

	err = l.accounts.EndAttempt(ctx, attempt.User.Subject)
	if err != nil {
		return user.User{}, fmt.Errorf("forget the tries: %w", err)
	}

	if attempt.MustChange {
		return user.User{}, errMustChange
	}

	return attempt.User, nil
}

// checkNewPassword reports whether the user can choose the new password.
func (c credentials) checkNewPassword() error {
	switch c.NewPassword {
	case "":
		return nil
	case c.Password:
		return errSamePassword
	default:
		//nolint:wrapcheck // the page shows it
		return password.Validate(c.NewPassword, c.Name)
	}
}

// verify returns the user when the password is right. It takes the same time
// for a name that does not exist, so nobody can find the names.
func (l *local) verify(
	ctx context.Context, given credentials,
) (Attempt, error) {
	release, err := l.enter(ctx)
	if err != nil {
		return Attempt{}, err
	}
	defer release()

	name, err := user.NewName(given.Name)
	if err != nil {
		_ = password.Hash(given.Password)

		return Attempt{}, errWrongPassword
	}

	attempt, err := l.accounts.StartAttempt(ctx, name)
	if errors.Is(err, user.ErrNotFound) {
		_ = password.Hash(given.Password)

		return Attempt{}, errWrongPassword
	}

	if err != nil {
		return Attempt{}, fmt.Errorf("find the user: %w", err)
	}

	if !password.Matches(attempt.Hash, given.Password) {
		return Attempt{}, fmt.Errorf(
			"%w: user %s", errWrongPassword, attempt.User.Name,
		)
	}

	return attempt, nil
}

// change sets the password that the user chose.
func (l *local) change(
	ctx context.Context, attempt Attempt, chosen string,
) error {
	release, err := l.enter(ctx)
	if err != nil {
		return err
	}
	defer release()

	err = l.accounts.SetPassword(
		ctx, attempt.User.Subject, password.Hash(chosen), false,
	)
	if err != nil {
		return fmt.Errorf("change the password: %w", err)
	}

	return nil
}

// enter waits for a place to hash a password.
func (l *local) enter(ctx context.Context) (func(), error) {
	select {
	case l.hashing <- struct{}{}:
		return func() { <-l.hashing }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for a place: %w", ctx.Err())
	}
}

// renew reads the account again.
func (l *local) renew(ctx context.Context, login Login) (Login, error) {
	now := l.now()
	if !now.Before(login.ExpiresAt) ||
		now.After(login.CheckedUntil.Add(idleTime)) {
		return Login{}, ErrSignedOut
	}

	account, err := l.accounts.Get(ctx, login.User.Subject)
	if errors.Is(err, user.ErrNotFound) {
		return Login{}, ErrSignedOut
	}

	if err != nil {
		return Login{}, fmt.Errorf("read the account: %w", err)
	}

	if !account.Enabled {
		return Login{}, ErrSignedOut
	}

	login.User.Name, login.User.Roles = account.Name, account.Roles

	login.CheckedUntil = now.Add(confirmEvery)
	if login.CheckedUntil.After(login.ExpiresAt) {
		login.CheckedUntil = login.ExpiresAt
	}

	return login, nil
}

// bearer refuses each token, because only a provider has such ones.
func (*local) bearer(context.Context, string) (user.User, error) {
	return user.User{}, ErrSignedOut
}

func (*local) signOutURL(context.Context, Login) (string, error) {
	return "", nil
}
