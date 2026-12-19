package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTheRegistrationPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("auth/Register").AssertTitle("会員登録 · Laravel")
}

func TestNewUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Sauna Taro"},
		"email":                 {"Taro@Example.com"},
		"password":              {"totonotta"},
		"password_confirmation": {"totonotta"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"name":              "Sauna Taro",
		"email":             "taro@example.com",
		"email_verified_at": nil,
		"is_admin":          false,
	})
	emails.AssertQueued(func(m mails.VerifyEmail, email mail.QueuedEmail) bool {
		return email.HasTo("taro@example.com") && m.Name == "Sauna Taro"
	})
}

func TestRegistrationRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {""},
		"email":                 {existing.Email},
		"password":              {"short"},
		"password_confirmation": {"short"},
	}).
		AssertInvalidMessage("name", "名前を入力してください。").
		AssertInvalidMessage("email", "このメールアドレスはすでに登録されています。").
		AssertInvalidMessage("password", "パスワードは8文字以上で入力してください。").
		AssertGuest()

	client.AssertDatabaseCount("users", 1)
}

func TestRegistrationMessagesAreInJapanese(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {strings.Repeat("あ", 256)},
		"email":                 {"not-an-email"},
		"password":              {"totonotta"},
		"password_confirmation": {"different"},
	}).
		AssertInvalidMessage("name", "名前は255文字以内で入力してください。").
		AssertInvalidMessage("email", "メールアドレスの形式が正しくありません。").
		AssertInvalidMessage("password", "パスワードが確認用の入力と一致しません。")
}

func TestRegisteredPasswordsAreHashed(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Sauna Taro"},
		"email":                 {"taro@example.com"},
		"password":              {"totonotta"},
		"password_confirmation": {"totonotta"},
	}).AssertRedirect("/dashboard")

	user, err := model.Query[models.User]().Where("email", "=", "taro@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Password == "totonotta" {
		t.Error("the password was stored as plain text")
	}
}

func TestLoggedInUsersCannotSeeTheRegistrationPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/register").AssertRedirect("/dashboard")
}
