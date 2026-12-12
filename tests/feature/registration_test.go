package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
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
	emails.AssertQueued(func(m auth.VerificationEmail, email mail.QueuedEmail) bool {
		return email.HasTo("taro@example.com")
	})
}

func TestRegistrationRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {""},
		"email":                 {existing.Email},
		"password":              {"short"},
		"password_confirmation": {"different"},
	}).AssertInvalid("name", "email", "password").AssertGuest()

	client.AssertDatabaseCount("users", 1)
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
