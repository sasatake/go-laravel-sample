package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	canManageFacility, err := canManageFacility(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{"canManageFacility": canManageFacility})
}

func canManageFacility(r *web.Request) (bool, error) {
	facility, err := models.CurrentFacility(r)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return auth.Can(r, models.UpdateFacility(&facility))
}
