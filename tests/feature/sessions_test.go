package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/Login").AssertTitle("ログイン · Laravel")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user).
		AssertCookieMissing("remember_web")

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.email", user.Email)
}

func TestUsersCanAskToBeRemembered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"1"}}).
		AssertRedirect("/dashboard").
		AssertCookiePresent("remember_web")
}

func TestUsersCannotLogInWithTheWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalidMessage("email", "メールアドレスまたはパスワードが正しくありません。").
		AssertGuest()
}

func TestUnknownEmailsGetTheSameLoginError(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", url.Values{"email": {"nobody@example.com"}, "password": {"password"}}).
		AssertInvalidMessage("email", "メールアドレスまたはパスワードが正しくありません。").
		AssertGuest()
}

func TestLoginIsThrottledAfterFiveFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).AssertInvalid("email")
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "ログインの試行回数が多すぎます").
		AssertGuest()
}

func TestLoginRequiresAnEmailAndPassword(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", url.Values{"email": {""}, "password": {""}}).
		AssertInvalidMessage("email", "メールアドレスを入力してください。").
		AssertInvalidMessage("password", "パスワードを入力してください。")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/logout", nil).AssertRedirect("/login")
}
