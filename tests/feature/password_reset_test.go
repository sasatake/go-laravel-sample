package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

const resetLinkSent = "登録されているメールアドレスであれば、パスワード再設定用のリンクを送信しました。"

func TestTheForgotPasswordPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/forgot-password").AssertOK().AssertInertia("auth/ForgotPassword")
}

func TestUsersCanRequestAResetLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirect("/forgot-password").
		AssertFlash("status", resetLinkSent)

	emails.AssertQueuedTimes[mails.ResetPassword](1)
}

func TestTheResetEmailIsInJapanese(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/forgot-password", url.Values{"email": {user.Email}})

	sent := emails.Queued[mails.ResetPassword]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	assertJapaneseLinkEmail(t, sent[0].Email, "パスワードの再設定", user.Name+" 様", "パスワードを再設定する", sent[0].Mailable.URL)
}

func TestResetLinkRequestsDoNotRevealUnknownEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"nobody@example.com"}}).
		AssertRedirect("/forgot-password").
		AssertFlash("status", resetLinkSent)

	emails.AssertNothingSent()
}

func TestResetLinkRequestsNeedAValidEmail(t *testing.T) {
	client := tests.New(t)

	client.Post("/forgot-password", url.Values{"email": {"not-an-email"}}).
		AssertInvalidMessage("email", "メールアドレスの形式が正しくありません。")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/forgot-password", url.Values{"email": {user.Email}})
	token := resetToken(t, emails)

	client.Get("/reset-password/"+token+"?email="+url.QueryEscape(user.Email)).
		AssertOK().
		AssertInertia("auth/ResetPassword").
		AssertProp("email", user.Email)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login").
		AssertFlash("status", "パスワードを再設定しました。新しいパスワードでログインしてください。")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).AssertAuthenticatedAs(&user)
}

func TestAnInvalidResetLinkShowsTheExpiredPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/reset-password/not-a-token?email=" + url.QueryEscape(user.Email)).
		AssertOK().
		AssertInertia("auth/ResetLinkExpired")
}

func TestPasswordsCannotBeResetWithAnInvalidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/reset-password", url.Values{
		"token":                 {"not-a-token"},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalidMessage("email", "このパスワード再設定用のリンクは無効か、有効期限が切れています。")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func resetToken(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	sent := emails.Queued[mails.ResetPassword]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimPrefix(link.Path, "/reset-password/")
}
