package saunarooms

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
	"app/rules"
)

type SaunaRoomForm struct {
	Name         string           `json:"name"`
	Kind         models.SaunaKind `json:"kind"`
	TemperatureC int              `json:"temperature_c"`
	Capacity     int              `json:"capacity"`
	SelfLoyly    bool             `json:"self_loyly"`
}

func (f *SaunaRoomForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxLength(255)).Label("名前"),
		rule.Field(&f.Kind, rules.Required, rules.In(models.SaunaKinds...)).Label("種類"),
		rule.Field(&f.TemperatureC, rules.Required, rules.Between(40, 130)).
			Label("設定温度").Invalid(rules.InvalidNumber),
		rule.Field(&f.Capacity, rules.Required, rules.Between(1, 200)).
			Label("定員").Invalid(rules.InvalidNumber),
	)
}

func Index(r *web.Request) *web.Response {
	facility, err := admin.Facility(r)
	if err != nil {
		return web.Fail(err)
	}

	saunaRooms, err := model.Related[models.SaunaRoom](&facility).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "サウナ室"})

	return inertia.Render("admin/saunarooms/Index", inertia.Props{"saunaRooms": saunaRooms})
}

func Create(r *web.Request) *web.Response {
	if _, err := admin.Facility(r); err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "サウナ室の追加"})

	return inertia.Render("admin/saunarooms/Create")
}

func Store(r *web.Request) *web.Response {
	facility, err := admin.Facility(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaunaRoomForm]()
	if err != nil {
		return web.Fail(err)
	}

	saunaRoom := models.SaunaRoom{
		FacilityID:   facility.ID,
		Name:         form.Name,
		Kind:         form.Kind,
		TemperatureC: form.TemperatureC,
		Capacity:     form.Capacity,
		SelfLoyly:    form.SelfLoyly,
	}
	if err := model.Create(r, &saunaRoom); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "サウナ室を追加しました。")

	return web.RedirectRoute("admin.sauna-rooms.index")
}

func Edit(r *web.Request) *web.Response {
	saunaRoom, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "サウナ室の編集"})

	return inertia.Render("admin/saunarooms/Edit", inertia.Props{"saunaRoom": saunaRoom})
}

func Update(r *web.Request) *web.Response {
	saunaRoom, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaunaRoomForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &saunaRoom, db.Values{
		"name":          form.Name,
		"kind":          form.Kind,
		"temperature_c": form.TemperatureC,
		"capacity":      form.Capacity,
		"self_loyly":    form.SelfLoyly,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "サウナ室を更新しました。")

	return web.RedirectRoute("admin.sauna-rooms.index")
}

func Destroy(r *web.Request) *web.Response {
	saunaRoom, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &saunaRoom); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "サウナ室を削除しました。")

	return web.RedirectRoute("admin.sauna-rooms.index")
}

func find(r *web.Request) (models.SaunaRoom, error) {
	facility, err := admin.Facility(r)
	if err != nil {
		return models.SaunaRoom{}, err
	}

	return model.Related[models.SaunaRoom](&facility).FromRoute(r)
}
