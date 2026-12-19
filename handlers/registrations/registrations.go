package registrations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/rules"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxLength(255)).Label("名前"),
		rule.Field(&f.Email, rules.Required, rules.Email, rules.MaxLength(255), rules.Unique[models.User]()).
			Label("メールアドレス"),
		rule.Field(&f.Password, rules.Required, rules.MinLength(8), rules.Password, rules.Confirmed).
			Label("パスワード"),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	err = auth.SendVerificationLinkWith(r, &user, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.VerifyEmail{Name: user.Name, URL: link})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
