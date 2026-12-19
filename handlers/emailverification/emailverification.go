package emailverification

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	err := auth.SendVerificationLinkWith(r, user, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.VerifyEmail{Name: user.Name, URL: link})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "確認用のリンクを再送信しました。")

	return web.Back()
}
