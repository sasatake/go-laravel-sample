package passwordresetlinks

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/rules"
)

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rules.Required, rules.Email).Label("メールアドレス"))
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.ResetPassword{Name: user.Name, URL: link})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "登録されているメールアドレスであれば、パスワード再設定用のリンクを送信しました。")

	return web.Back()
}
