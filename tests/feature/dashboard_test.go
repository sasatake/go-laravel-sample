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
