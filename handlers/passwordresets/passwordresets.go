package passwordresets

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rules.Required).Label("再設定用のトークン"),
		rule.Field(&f.Email, rules.Required, rules.Email).Label("メールアドレス"),
		rule.Field(&f.Password, rules.Required, rules.MinLength(8), rules.Password, rules.Confirmed).
			Label("新しいパスワード"),
	)
}

func Create(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")

	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return inertia.Render("auth/ResetLinkExpired")
	}

	return inertia.Render("auth/ResetPassword", inertia.Props{"token": token, "email": email})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if _, ok := errors.AsType[*web.InputError](err); ok {
		return web.Invalid("email", "このパスワード再設定用のリンクは無効か、有効期限が切れています。")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "パスワードを再設定しました。新しいパスワードでログインしてください。")

	return web.RedirectRoute("login")
}
