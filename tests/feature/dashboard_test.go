package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestVerifiedUsersCanSeeTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertTitle("マイページ · Laravel").
		AssertProp("auth.user.name", user.Name).
		AssertProp("auth.user.is_admin", false).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")
}

func TestGuestsSeeNoUserOnTheWelcomePage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("auth.user", nil)
}

func TestFacilityMembersSeeTheLinkToManageTheFacility(t *testing.T) {
	client := tests.New(t)
	facility := client.Create(factories.Facility)
	member := client.Create(factories.FacilityMember.For(facility).State(factories.Staff))
	other := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(member.User).Get("/dashboard").AssertProp("canManageFacility", true)
	client.ActingAs(&admin).Get("/dashboard").AssertProp("canManageFacility", true)
	client.ActingAs(&other).Get("/dashboard").AssertProp("canManageFacility", false)
}

func TestNoLinkToManageAFacilityWhenThereIsNone(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Get("/dashboard").AssertOK().AssertProp("canManageFacility", false)
}
