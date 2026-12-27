package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	adminfacilities "app/handlers/admin/facilities"
	"app/handlers/admin/saunarooms"
	"app/handlers/admin/waterbaths"
	"app/handlers/dashboard"
	"app/handlers/emailverification"
	"app/handlers/facilities"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/verifiedemails"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Singleton("facility", routing.Singleton{Show: facilities.Show})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register").
			WithHead(head.Head{Title: "会員登録"})
		route.Post("/register", registrations.Store)

		route.Get("/login", sessions.Create).Name("login").
			WithHead(head.Head{Title: "ログイン"})
		route.Post("/login", sessions.Store)

		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request").
			WithHead(head.Head{Title: "パスワードの再設定"})
		route.Post("/forgot-password", passwordresetlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset-link"))

		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset").
			WithHead(head.Head{Title: "新しいパスワードの設定"})
		route.Post("/reset-password", passwordresets.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", emailverification.Show).Name("verification.notice").
			WithHead(head.Head{Title: "メールアドレスの確認"})
		route.Post("/email/verification-notification", emailverification.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verifiedemails.Store).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Middleware(auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard").
				WithHead(head.Head{Title: "マイページ"})

			admin := route.Prefix("/admin").Name("admin.").WithHead(head.Head{Robots: "noindex, nofollow"})
			admin.Singleton("facility", routing.Singleton{
				Edit:   adminfacilities.Edit,
				Update: adminfacilities.Update,
			})
			admin.Resource("sauna-rooms", routing.Resource{
				Index:   saunarooms.Index,
				Create:  saunarooms.Create,
				Store:   saunarooms.Store,
				Edit:    saunarooms.Edit,
				Update:  saunarooms.Update,
				Destroy: saunarooms.Destroy,
			})
			admin.Resource("water-baths", routing.Resource{
				Index:   waterbaths.Index,
				Create:  waterbaths.Create,
				Store:   waterbaths.Store,
				Edit:    waterbaths.Edit,
				Update:  waterbaths.Update,
				Destroy: waterbaths.Destroy,
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
