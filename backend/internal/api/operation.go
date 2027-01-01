package api

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// operation is one call of the API.
type operation struct {
	handler http.Handler
	// name is the operationId in the contract. The audit log has it too.
	name string
	// route is the method and the path after [Prefix].
	route string
	// at finds the site where the user needs the permission.
	at place
	// permission is what a user needs to make the call. The contract has it as
	// x-permission.
	permission user.Permission
}

// changes reports whether the operation changes something.
func (o operation) changes() bool {
	return !strings.HasPrefix(o.route, http.MethodGet)
}

// needs returns what a user needs for this request. Some OCPP commands need
// less than the others.
func (o operation) needs(request *http.Request) user.Permission {
	if o.permission == user.CommandStations && slices.Contains(
		chargingCommands(), request.PathValue(actionParameter),
	) {
		return user.ControlCharging
	}

	return o.permission
}

const actionParameter = "action"

// chargingCommands returns the OCPP commands that a user with the permission
// [user.ControlCharging] may send.
func chargingCommands() []string {
	return []string{
		"RequestStartTransaction", "RequestStopTransaction",
		"UnlockConnector",
	}
}

// callerKey finds the caller in a context.
type callerKey struct{}

func withCaller(request *http.Request, caller user.User) *http.Request {
	return request.WithContext(
		context.WithValue(request.Context(), callerKey{}, caller),
	)
}

// callerOf returns who made the call. It is nobody, without a permission, for
// a context without a caller.
func callerOf(ctx context.Context) user.User {
	caller, found := ctx.Value(callerKey{}).(user.User)
	if !found {
		return user.User{
			Subject: "", Name: "", Roles: nil, Granted: nil,
		}
	}

	return caller
}

// operations returns every call of the API.
func (h *handler) operations() []operation {
	return slices.Concat(
		h.stationCalls(), h.siteAndTokenCalls(), h.recordCalls(),
		h.userCalls(), h.programCalls(),
	)
}

func (h *handler) stationCalls() []operation {
	return []operation{
		{
			h.answer(h.listStations), "listStations", "GET /stations",
			anywhere(), user.ReadStations,
		},
		{
			h.answer(h.createStation), "createStation", "POST /stations",
			anywhere(), user.WriteStations,
		},
		{
			h.answer(h.getStation), "getStation", "GET /stations/{id}",
			h.atStation(), user.ReadStations,
		},
		{
			h.answer(h.deleteStation), "deleteStation",
			"DELETE /stations/{id}", h.atStation(), user.WriteStations,
		},
		{
			h.answer(h.setStationSite), "setStationSite",
			"PUT /stations/{id}/site", h.atStation(), user.WriteStations,
		},
		{
			h.answer(h.secureStation), "secureStation",
			"PUT /stations/{id}/security", h.atStation(), user.SecureStations,
		},
		{
			h.commands,
			"sendCommand",
			"POST /stations/{id}/commands/{action}",
			h.atStation(),
			user.CommandStations,
		},
	}
}

//nolint:dupl // two tables with the same columns
func (h *handler) siteAndTokenCalls() []operation {
	return []operation{
		{
			h.answer(h.listSites),
			"listSites",
			"GET /sites",
			anywhere(),
			user.ReadSites,
		},
		{
			h.answer(h.createSite),
			"createSite",
			"POST /sites",
			everywhere(),
			user.WriteSites,
		},
		{
			h.answer(h.getSite),
			"getSite",
			"GET /sites/{id}",
			atSite(),
			user.ReadSites,
		},
		{
			h.answer(h.replaceSite), "replaceSite", "PUT /sites/{id}",
			atSite(), user.WriteSites,
		},
		{
			h.answer(h.deleteSite), "deleteSite", "DELETE /sites/{id}",
			everywhere(), user.WriteSites,
		},
		{
			h.answer(h.listTokens),
			"listTokens",
			"GET /tokens",
			everywhere(),
			user.ReadTokens,
		},
		{
			h.answer(h.getToken), "getToken", "GET /tokens/{id}",
			everywhere(), user.ReadTokens,
		},
		{
			h.answer(h.setToken), "setToken", "PUT /tokens/{id}",
			everywhere(), user.WriteTokens,
		},
		{
			h.answer(h.deleteToken), "deleteToken", "DELETE /tokens/{id}",
			everywhere(), user.WriteTokens,
		},
	}
}

func (h *handler) recordCalls() []operation {
	return []operation{
		{
			h.answer(h.listSessions), "listSessions", "GET /sessions",
			anywhere(), user.ReadSessions,
		},
		{
			h.answer(h.listAudit),
			"listAudit",
			"GET /audit",
			everywhere(),
			user.ReadAudit,
		},
	}
}

//nolint:dupl // two tables with the same columns
func (h *handler) userCalls() []operation {
	return []operation{
		{
			h.withUsers(h.listUsers), "listUsers", "GET /users",
			everywhere(), user.ReadUsers,
		},
		{
			h.withUsers(h.createUser), "createUser", "POST /users",
			everywhere(), user.WriteUsers,
		},
		{
			h.withUsers(h.getUser), "getUser", "GET /users/{id}",
			everywhere(), user.ReadUsers,
		},
		{
			h.withUsers(h.replaceUser), "replaceUser", "PUT /users/{id}",
			everywhere(), user.WriteUsers,
		},
		{
			h.withUsers(h.deleteUser), "deleteUser", "DELETE /users/{id}",
			everywhere(), user.WriteUsers,
		},
		{
			h.withUsers(h.resetPassword), "resetPassword",
			"POST /users/{id}/password", everywhere(), user.WriteUsers,
		},
		{
			h.answer(h.listRoles),
			"listRoles",
			"GET /roles",
			everywhere(),
			user.ReadUsers,
		},
		{
			h.answer(h.setRole), "setRole", "PUT /roles/{name}",
			everywhere(), user.WriteRoles,
		},
		{
			h.answer(h.deleteRole), "deleteRole", "DELETE /roles/{name}",
			everywhere(), user.WriteRoles,
		},
	}
}

func (h *handler) programCalls() []operation {
	return []operation{
		{
			h.answer(h.listPrograms), "listPrograms", "GET /programs",
			everywhere(), user.ReadUsers,
		},
		{
			h.answer(h.createProgram), "createProgram", "POST /programs",
			everywhere(), user.WriteUsers,
		},
		{
			h.answer(h.deleteProgram), "deleteProgram",
			"DELETE /programs/{id}", everywhere(), user.WriteUsers,
		},
	}
}
