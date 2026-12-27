package waterbaths

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
	"app/rules"
)

type WaterBathForm struct {
	Name         string          `json:"name"`
	TemperatureC numeric.Decimal `json:"temperature_c"`
	DepthCm      *int            `json:"depth_cm"`
}

func (f *WaterBathForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxLength(255)).Label("名前"),
		rule.Field(&f.TemperatureC, rules.Required, rules.Between(0, 40), rules.DecimalPlaces(1)).
			Label("水温").Invalid(rules.InvalidNumber),
		rule.Field(&f.DepthCm, rules.Between(10, 300)).Label("深さ").Invalid(rules.InvalidNumber),
	)
}

func Index(r *web.Request) *web.Response {
	facility, err := admin.Facility(r)
	if err != nil {
		return web.Fail(err)
	}

	waterBaths, err := model.Related[models.WaterBath](&facility).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "水風呂"})

	return inertia.Render("admin/waterbaths/Index", inertia.Props{"waterBaths": waterBaths})
}

func Create(r *web.Request) *web.Response {
	if _, err := admin.Facility(r); err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "水風呂の追加"})

	return inertia.Render("admin/waterbaths/Create")
}

func Store(r *web.Request) *web.Response {
	facility, err := admin.Facility(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[WaterBathForm]()
	if err != nil {
		return web.Fail(err)
	}

	waterBath := models.WaterBath{
		FacilityID:   facility.ID,
		Name:         form.Name,
		TemperatureC: form.TemperatureC,
		DepthCm:      form.DepthCm,
	}
	if err := model.Create(r, &waterBath); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "水風呂を追加しました。")

	return web.RedirectRoute("admin.water-baths.index")
}

func Edit(r *web.Request) *web.Response {
	waterBath, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "水風呂の編集"})

	return inertia.Render("admin/waterbaths/Edit", inertia.Props{"waterBath": waterBath})
}

func Update(r *web.Request) *web.Response {
	waterBath, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[WaterBathForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &waterBath, db.Values{
		"name":          form.Name,
		"temperature_c": form.TemperatureC,
		"depth_cm":      form.DepthCm,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "水風呂を更新しました。")

	return web.RedirectRoute("admin.water-baths.index")
}

func Destroy(r *web.Request) *web.Response {
	waterBath, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &waterBath); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "水風呂を削除しました。")

	return web.RedirectRoute("admin.water-baths.index")
}

func find(r *web.Request) (models.WaterBath, error) {
	facility, err := admin.Facility(r)
	if err != nil {
		return models.WaterBath{}, err
	}

	return model.Related[models.WaterBath](&facility).FromRoute(r)
}
