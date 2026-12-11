package collection

import (
	"context"
	"fmt"

	"github.com/OpenSlides/openslides-go/datastore/dsfetch"
	"github.com/OpenSlides/openslides-go/datastore/dstypes"
	"github.com/OpenSlides/openslides-go/perm"
	"github.com/OpenSlides/openslides-go/set"
)

// Group handels restrictions of the collection group.
//
// The user can see a group, if the user can see the group's meeting.
// Organization managers can see all groups.
//
// Mode A: The user can see the group.
//
// Mode B: The user is in the group, has permission `user.can_see` or is Organization manager
type Group struct{}

// Name returns the collection name.
func (g Group) Name() string {
	return "group"
}

// MeetingID returns the meetingID for the object.
func (g Group) MeetingID(ctx context.Context, ds *dsfetch.Fetch, id int) (int, bool, error) {
	meetingID, err := ds.Group_MeetingID(id).Value(ctx)
	if err != nil {
		return 0, false, fmt.Errorf("fetching meeting id of group %d: %w", id, err)
	}

	return meetingID, true, nil
}

// Modes returns the field restricters for the collection group.
func (g Group) Modes(mode string) FieldRestricter {
	switch mode {
	case "A":
		return g.see
	case "B":
		return g.modeB
	}
	return nil
}

func (g Group) see(ctx context.Context, ds *dsfetch.Fetch, groupIDs ...int) ([]int, error) {
	requestUser, err := perm.RequestUserFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting request user: %w", err)
	}

	isOrgaManager, err := perm.HasOrganizationManagementLevel(ctx, ds, requestUser, dstypes.User_OrganizationManagementLevelCanManageOrganization)
	if err != nil {
		return nil, fmt.Errorf("checking for superadmin: %w", err)
	}

	if isOrgaManager {
		return groupIDs, nil
	}

	return eachMeeting(ctx, ds, g, groupIDs, func(meetingID int, ids []int) ([]int, error) {
		canSee, err := Collection(ctx, Meeting{}.Name()).Modes("B")(ctx, ds, meetingID)
		if err != nil {
			return nil, fmt.Errorf("can see meeting %d: %w", meetingID, err)
		}

		if len(canSee) == 1 {
			return ids, nil
		}
		return nil, nil
	})
}

func (g Group) modeB(ctx context.Context, ds *dsfetch.Fetch, groupIDs ...int) ([]int, error) {
	requestUser, err := perm.RequestUserFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting request user: %w", err)
	}

	isOrgaManager, err := perm.HasOrganizationManagementLevel(ctx, ds, requestUser, dstypes.User_OrganizationManagementLevelCanManageOrganization)
	if err != nil {
		return nil, fmt.Errorf("checking for superadmin: %w", err)
	}

	if isOrgaManager {
		return groupIDs, nil
	}

	var requestMeetingUserIDs set.Set[int]
	if requestUser != 0 {
		meetingUserIDs, err := ds.User_MeetingUserIDs(requestUser).Value(ctx)
		if err != nil {
			return nil, fmt.Errorf("getting meeting_user ids of request user %d: %w", requestUser, err)
		}
		requestMeetingUserIDs = set.New(meetingUserIDs...)
	}

	return eachMeeting(ctx, ds, g, groupIDs, func(meetingID int, ids []int) ([]int, error) {
		perms, err := perm.FromContext(ctx, meetingID)
		if err != nil {
			return nil, fmt.Errorf("getting permission for meeting %d: %w", meetingID, err)
		}

		if perms.Has(perm.UserCanSee) {
			return ids, nil
		}

		return eachCondition(ids, func(groupID int) (bool, error) {
			groupMeetingUserIDs, err := ds.Group_MeetingUserIDs(groupID).Value(ctx)
			if err != nil {
				return false, fmt.Errorf("getting meeting_user ids of group %d: %w", groupID, err)
			}

			for _, meetingUserID := range groupMeetingUserIDs {
				if requestMeetingUserIDs.Has(meetingUserID) {
					return true, nil
				}
			}

			return false, nil
		})
	})
}
