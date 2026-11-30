package collection

import (
	"context"
	"fmt"

	"github.com/OpenSlides/openslides-go/datastore/dsfetch"
	"github.com/OpenSlides/openslides-go/datastore/dstypes"
	"github.com/OpenSlides/openslides-go/perm"
)

// IdmCondition handels restrictions of the collection idm_condition.
//
// Mode A: Only organization admins can see the entry.
type IdmCondition struct{}

// Name returns the collection name.
func (i IdmCondition) Name() string {
	return "idm_condition"
}

// MeetingID returns the meetingID for the object.
func (i IdmCondition) MeetingID(ctx context.Context, ds *dsfetch.Fetch, id int) (int, bool, error) {
	return 0, false, nil
}

// Modes returns the field restricters for the collection.
func (i IdmCondition) Modes(mode string) FieldRestricter {
	switch mode {
	case "A":
		return i.see
	}
	return nil
}

func (i IdmCondition) see(ctx context.Context, ds *dsfetch.Fetch, ids ...int) ([]int, error) {
	requestUser, err := perm.RequestUserFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting request user: %w", err)
	}

	isOrgaAdmin, err := perm.HasOrganizationManagementLevel(ctx, ds, requestUser, dstypes.User_OrganizationManagementLevelCanManageOrganization)
	if err != nil {
		return nil, fmt.Errorf("checking for superadmin: %w", err)
	}

	if isOrgaAdmin {
		return ids, nil
	}

	return nil, nil
}
