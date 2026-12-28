package api

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/evcore/backend/internal/site"
	"github.com/evcorehq/evcore/backend/internal/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// place is where a caller needs the permission of an operation.
type place struct {
	// site returns the site of what the path names. Nil means that the
	// permission somewhere is enough here, and that the call itself looks at
	// the sites.
	site func(request *http.Request) (int64, error)
	// missing is the answer to a caller who may not see what the path names.
	// It is the same as for something that does not exist.
	missing error
	// sees is the permission to see what the path names.
	sees user.Permission
}

// anywhere is for a call that looks at the sites itself.
func anywhere() place {
	return place{site: nil, missing: nil, sees: ""}
}

// everywhere is for what belongs to no site.
func everywhere() place {
	return place{
		site: func(*http.Request) (int64, error) { return user.NoSite, nil },
		sees: "", missing: nil,
	}
}

// atStation is the site of the station in the path.
func (h *handler) atStation() place {
	return place{
		site: func(request *http.Request) (int64, error) {
			return h.sites.OfStation(
				request.Context(), request.PathValue(idParameter),
			)
		},
		sees:    user.ReadStations,
		missing: status.Error(codes.NotFound, "no such station"),
	}
}

// atSite is the site in the path.
func atSite() place {
	return place{
		site: func(request *http.Request) (int64, error) {
			return parseID(idParameter, request.PathValue(idParameter))
		},
		sees: user.ReadSites, missing: site.ErrNotFound,
	}
}

// permit returns nil when the caller may make the request.
func permit(
	request *http.Request, called operation, caller user.User,
) error {
	needed := called.needs(request)
	refusal := fmt.Errorf(
		"%w: this needs the permission %s", user.ErrForbidden, needed,
	)

	if !caller.May(needed) {
		return refusal
	}

	if called.at.site == nil {
		return nil
	}

	siteID, err := called.at.site(request)

	switch {
	case err != nil:
		return err
	case caller.MayAt(needed, siteID):
		return nil
	case called.at.missing != nil && !caller.MayAt(called.at.sees, siteID):
		return called.at.missing
	default:
		return fmt.Errorf("%w here", refusal)
	}
}
