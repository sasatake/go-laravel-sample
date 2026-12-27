package facilities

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

type FacilityForm struct {
	Name           string                `json:"name"`
	Description    string                `json:"description"`
	Address        string                `json:"address"`
	Latitude       numeric.Decimal       `json:"latitude"`
	Longitude      numeric.Decimal       `json:"longitude"`
	Timezone       string                `json:"timezone"`
	HasOutdoorRest bool                  `json:"has_outdoor_rest"`
	Status         models.FacilityStatus `json:"status"`
}

func (f *FacilityForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxLength(255)).Label("施設名"),
		rule.Field(&f.Description, rules.Required, rules.MaxLength(2000)).Label("説明"),
		rule.Field(&f.Address, rules.Required, rules.MaxLength(255)).Label("住所"),
		rule.Field(&f.Latitude, rules.Required, rules.Between(-90, 90), rules.DecimalPlaces(6)).
			Label("緯度").Invalid(rules.InvalidNumber),
		rule.Field(&f.Longitude, rules.Required, rules.Between(-180, 180), rules.DecimalPlaces(6)).
			Label("経度").Invalid(rules.InvalidNumber),
		rule.Field(&f.Timezone, rules.Required, rules.Timezone).Label("タイムゾーン"),
		rule.Field(&f.Status, rules.Required, rules.In(models.FacilityDraft, models.FacilityPublished)).
			Label("公開の状態"),
	)
}

func Edit(r *web.Request) *web.Response {
	facility, err := admin.Facility(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "施設の情報"})

	return inertia.Render("admin/facilities/Edit", inertia.Props{"facility": facility})
}

func Update(r *web.Request) *web.Response {
	facility, err := admin.Facility(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[FacilityForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &facility, db.Values{
		"name":             form.Name,
		"description":      form.Description,
		"address":          form.Address,
		"latitude":         form.Latitude,
		"longitude":        form.Longitude,
		"timezone":         form.Timezone,
		"has_outdoor_rest": form.HasOutdoorRest,
		"status":           form.Status,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "施設の情報を更新しました。")

	return web.RedirectRoute("admin.facility.edit")
}
