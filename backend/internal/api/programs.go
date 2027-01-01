package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
)

type programJSON struct {
	CreatedAt time.Time  `json:"createdAt"`
	ExpiresAt *time.Time `json:"expiresAt"`
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Roles     []string   `json:"roles"`
}

type newProgramJSON struct {
	ExpiresAt *time.Time `json:"expiresAt"`
	Name      string     `json:"name"`
	Roles     []string   `json:"roles"`
}

type programsJSON struct {
	NextPageToken string        `json:"nextPageToken"`
	Programs      []programJSON `json:"programs"`
}

type createdProgramJSON struct {
	Token   string      `json:"token"`
	Program programJSON `json:"program"`
}

func (h *handler) listPrograms(request *http.Request) (answer, error) {
	query := request.URL.Query()

	size, err := sizeOf(query)
	if err != nil {
		return answer{}, err
	}

	after, err := textOf(query, pageToken)
	if err != nil {
		return answer{}, err
	}

	programs, err := h.programs.List(request.Context(), after, size+more)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	programs, next := cut(programs, size, func(last user.Program) string {
		return last.Name
	})

	return found(programsJSON{
		NextPageToken: next, Programs: convert(programs, newProgram),
	}), nil
}

func (h *handler) createProgram(request *http.Request) (answer, error) {
	var body newProgramJSON

	err := decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	wanted := user.Program{
		CreatedAt: time.Time{}, ExpiresAt: time.Time{}, ID: "",
		Name: body.Name, Roles: nil,
	}

	if body.ExpiresAt != nil {
		if !body.ExpiresAt.After(time.Now()) {
			return answer{}, fmt.Errorf(
				"%w: expiresAt is in the past", errBadRequest,
			)
		}

		wanted.ExpiresAt = *body.ExpiresAt
	}

	wanted.Roles, err = h.givable(request.Context(), body.Roles)
	if err != nil {
		return answer{}, err
	}

	token, key := signin.NewToken()

	added, err := h.programs.Create(request.Context(), wanted, key)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return created(createdProgramJSON{
		Token: token, Program: newProgram(added),
	}, "/programs/"+added.ID), nil
}

func (h *handler) deleteProgram(request *http.Request) (answer, error) {
	ctx, programID := request.Context(), request.PathValue(idParameter)

	program, err := h.programs.Get(ctx, programID)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	roles, err := h.roles.List(ctx)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	err = mayGive(callerOf(ctx), user.Held(roles, program.Roles))
	if err != nil {
		return answer{}, err
	}

	return done(), h.programs.Delete(ctx, programID)
}

func newProgram(from user.Program) programJSON {
	return programJSON{
		CreatedAt: from.CreatedAt.UTC(), ExpiresAt: knownTime(from.ExpiresAt),
		ID: from.ID, Name: from.Name,
		// An empty list in JSON, not null.
		Roles: append([]string{}, from.Roles...),
	}
}
