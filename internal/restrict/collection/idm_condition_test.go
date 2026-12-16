package collection_test

import (
	"testing"

	"github.com/OpenSlides/openslides-autoupdate-service/internal/restrict/collection"
)

func TestIDMConditionModeA(t *testing.T) {
	f := collection.IDMCondition{}.Modes("A")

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
		"orga manager",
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
