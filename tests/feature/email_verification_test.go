package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestUnverifiedUsersAreSentToTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/email/verify")

	client.ActingAs(&user).Get("/email/verify").
		AssertOK().
		AssertInertia("auth/VerifyEmail").
		AssertProp("email", user.Email)
}

func TestVerifiedUsersSkipTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/email/verify").AssertRedirect("/dashboard")
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	link := verificationLink(t, emails)

	client.ActingAs(&user).Get(link).
		AssertRedirect("/dashboard").
		AssertFlash("status", "メールアドレスを確認しました。")

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verified.EmailVerifiedAt == nil {
		t.Error("expected email_verified_at to be set")
	}
}

func TestATamperedVerificationLinkIsRejected(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	link := verificationLink(t, emails) + "0"

	client.ActingAs(&user).Get(link).
		AssertRedirect("/email/verify").
		AssertFlash("status", "確認用のリンクが無効か、有効期限が切れています。もう一度送信してください。")

	unverified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unverified.EmailVerifiedAt != nil {
		t.Error("expected email_verified_at to stay empty")
	}
}

func TestTheVerificationEmailIsInJapanese(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil).
		AssertFlash("status", "確認用のリンクを再送信しました。")

	sent := emails.Queued[mails.VerifyEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	assertJapaneseLinkEmail(t, sent[0].Email, "メールアドレスの確認", user.Name+" 様", "メールアドレスを確認する", sent[0].Mailable.URL)
}

func TestVerifiedUsersAreNotSentAnotherLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/email/verification-notification", nil).AssertRedirect("/dashboard")

	emails.AssertNothingSent()
}

func TestGuestsCannotSeeTheVerificationNotice(t *testing.T) {
	client := tests.New(t)

	client.Get("/email/verify").AssertRedirect("/login")
}

func verificationLink(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	sent := emails.Queued[mails.VerifyEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	return link.RequestURI()
}

func assertJapaneseLinkEmail(t *testing.T, email *mail.Email, subject, greeting, button, link string) {
	t.Helper()

	if email.Subject != subject {
		t.Errorf("subject = %q, want %q", email.Subject, subject)
	}

	for _, want := range []string{greeting, button, "このリンクの有効期限は 60 分です。", "ボタンが押せない場合は"} {
		if !strings.Contains(email.HTML, want) {
			t.Errorf("HTML body is missing %q", want)
		}
	}
	if !strings.Contains(email.Text, button+": "+link) {
		t.Errorf("text body is missing the button link:\n%s", email.Text)
	}

	for _, english := range []string{"This link expires", "If the button doesn't work", "All rights reserved"} {
		if strings.Contains(email.HTML, english) {
			t.Errorf("HTML body still contains %q", english)
		}
	}
}
