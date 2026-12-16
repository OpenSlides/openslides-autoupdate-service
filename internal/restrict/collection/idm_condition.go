package collection

import (
	"context"
	"fmt"

	"github.com/OpenSlides/openslides-go/datastore/dsfetch"
	"github.com/OpenSlides/openslides-go/datastore/dstypes"
	"github.com/OpenSlides/openslides-go/perm"
)

// IDMCondition handels restrictions of the collection idm_condition.
//
// Mode A: Only organization manager can see the entry.
type IDMCondition struct{}

// Name returns the collection name.
func (i IDMCondition) Name() string {
	return "idm_condition"
}

// MeetingID returns the meetingID for the object.
func (i IDMCondition) MeetingID(ctx context.Context, ds *dsfetch.Fetch, id int) (int, bool, error) {
	return 0, false, nil
}

// Modes returns the field restricters for the collection.
func (i IDMCondition) Modes(mode string) FieldRestricter {
	switch mode {
	case "A":
		return i.see
	}
	return nil
}

func (i IDMCondition) see(ctx context.Context, ds *dsfetch.Fetch, ids ...int) ([]int, error) {
	requestUser, err := perm.RequestUserFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting request user: %w", err)
	}

	isOrgaManager, err := perm.HasOrganizationManagementLevel(ctx, ds, requestUser, dstypes.User_OrganizationManagementLevelCanManageOrganization)
	if err != nil {
		return nil, fmt.Errorf("checking for orga manager: %w", err)
	}

	if isOrgaManager {
		return ids, nil
	}

	return nil, nil
}
