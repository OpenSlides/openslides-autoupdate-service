package collection_test

import (
	"testing"

	"github.com/OpenSlides/openslides-autoupdate-service/internal/restrict/collection"
)

func TestOrganizationModeA(t *testing.T) {
	f := collection.Organization{}.Modes("A")

	testCase(
		"no perms",
		t,
		f,
		true,
		``,
	)
}

func TestOrganizationModeB(t *testing.T) {
	f := collection.Organization{}.Modes("B")

	testCase(
		"Public access",
		t,
		f,
		false,
		``,
		withRequestUser(0),
	)

	testCase(
		"logged in",
		t,
		f,
		true,
		``,
		withRequestUser(1),
	)
}

func TestOrganizationModeC(t *testing.T) {
	f := collection.Organization{}.Modes("C")

	testCase(
		"Public access",
		t,
		f,
		false,
		``,
		withRequestUser(0),
	)

	testCase(
		"logged in",
		t,
		f,
		false,
		``,
		withRequestUser(1),
	)

	testCase(
		"OML can manage users",
		t,
		f,
		true,
		`---
		user/1/organization_management_level: can_manage_users
		`,
		withRequestUser(1),
	)
}

func TestOrganizationModeE(t *testing.T) {
	f := collection.Organization{}.Modes("E")

	testCase(
		"Public access",
		t,
		f,
		false,
		``,
		withRequestUser(0),
	)

	testCase(
		"logged in",
		t,
		f,
		false,
		``,
		withRequestUser(1),
	)

	testCase(
		"normal user in meeting",
		t,
		f,
		false,
		`---
		meeting/7:
			admin_group_id: 8

		user/1/meeting_user_ids: [10]
		group/6/id: 6
		meeting_user/10:
			group_ids: [6]
			meeting_id: 7
		`,
		withRequestUser(1),
	)

	testCase(
		"meeting admin",
		t,
		f,
		true,
		`---
		meeting/7:
			admin_group_id: 8

		user/1/meeting_user_ids: [10]
		group/8/admin_group_for_meeting_id: 7
		meeting_user/10:
			group_ids: [8]
			meeting_id: 7
		`,
		withRequestUser(1),
	)

	testCase(
		"committee admin",
		t,
		f,
		true,
		`---
		user/1/committee_management_ids: [1]
		`,
		withRequestUser(1),
	)

}

func TestOrganizationModeD(t *testing.T) {
	f := collection.Organization{}.Modes("D")

	testCase(
		"Public access",
		t,
		f,
		false,
		``,
		withRequestUser(0),
	)

	testCase(
		"logged in",
		t,
		f,
		false,
		``,
		withRequestUser(1),
	)

	testCase(
		"orga admin",
		t,
		f,
		false,
		`---
		user/1/organization_management_level: can_manage_organization
		`,
		withRequestUser(1),
	)

	testCase(
		"orga admin",
		t,
		f,
		true,
		`---
		user/1/organization_management_level: superadmin
		`,
		withRequestUser(1),
	)
}

func TestOrganizationModeF(t *testing.T) {
	f := collection.Organization{}.Modes("F")

	testCase(
		"Public access",
		t,
		f,
		false,
		``,
		withRequestUser(0),
	)

	testCase(
		"logged in",
		t,
		f,
		false,
		``,
		withRequestUser(1),
	)

	testCase(
		"committee admin",
		t,
		f,
		false,
		`---
		user/1/committee_management_ids: [1]
		`,
		withRequestUser(1),
	)

	testCase(
		"orga admin",
		t,
		f,
		true,
		`---
		user/1/organization_management_level: can_manage_organization
		`,
		withRequestUser(1),
	)

	testCase(
		"super admin",
		t,
		f,
		true,
		`---
		user/1/organization_management_level: superadmin
		`,
		withRequestUser(1),
	)
}
