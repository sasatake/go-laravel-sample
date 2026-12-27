package facilities

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	facility, err := models.CurrentFacility(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewFacility(&facility)); err != nil {
		return web.Fail(err)
	}

	saunaRooms, err := model.Related[models.SaunaRoom](&facility).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	waterBaths, err := model.Related[models.WaterBath](&facility).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: facility.Name})

	return inertia.Render("facilities/Show", inertia.Props{
		"facility":   facility,
		"saunaRooms": saunaRooms,
		"waterBaths": waterBaths,
	})
}
