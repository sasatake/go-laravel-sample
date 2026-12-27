package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func facilityForm(overrides url.Values) url.Values {
	form := url.Values{
		"name":             {"サウナ ととのい"},
		"description":      {"静かなサウナです。"},
		"address":          {"東京都千代田区1-1"},
		"latitude":         {"35.123456"},
		"longitude":        {"139.654321"},
		"timezone":         {"Asia/Tokyo"},
		"has_outdoor_rest": {"on"},
		"status":           {"published"},
	}
	for key, value := range overrides {
		form[key] = value
	}

	return form
}

func TestMembersAndAdminsCanEditTheFacility(t *testing.T) {
	client := tests.New(t)
	facility := client.Create(factories.Facility)
	owner := client.Create(factories.FacilityMember.For(facility))
	staff := client.Create(factories.FacilityMember.For(facility).State(factories.Staff))
	admin := client.Create(factories.User.State(factories.Admin))

	for _, user := range []*models.User{owner.User, staff.User, &admin} {
		client.ActingAs(user).Get("/admin/facility/edit").
			AssertOK().
			AssertInertia("admin/facilities/Edit").
			AssertProp("facility.id", facility.ID)

		client.ActingAs(user).Put("/admin/facility", facilityForm(url.Values{"name": {user.Name + "の施設"}})).
			AssertRedirect("/admin/facility/edit").
			AssertFlash("status", "施設の情報を更新しました。")

		client.AssertDatabaseHas("facilities", db.Values{"id": facility.ID, "name": user.Name + "の施設"})
	}

	client.AssertDatabaseHas("facilities", db.Values{
		"id":               facility.ID,
		"slug":             facility.Slug,
		"latitude":         "35.123456",
		"has_outdoor_rest": true,
	})
}

func TestTheSlugCannotBeChanged(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)

	client.ActingAs(member.User).Put("/admin/facility", facilityForm(url.Values{"slug": {"changed"}})).
		AssertRedirect("/admin/facility/edit")

	client.AssertDatabaseHas("facilities", db.Values{"id": member.FacilityID, "slug": member.Facility.Slug})
}

func TestNonMembersCannotEditTheFacility(t *testing.T) {
	client := tests.New(t)
	facility := client.Create(factories.Facility)
	other := client.Create(factories.User)
	client.Create(factories.FacilityMember)

	client.ActingAs(&other).Get("/admin/facility/edit").AssertForbidden()
	client.ActingAs(&other).Put("/admin/facility", facilityForm(nil)).AssertForbidden()

	client.AssertDatabaseHas("facilities", db.Values{"id": facility.ID, "name": facility.Name})
}

func TestGuestsAreSentToLoginFromTheAdminPages(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Facility)

	client.Get("/admin/facility/edit").AssertRedirect("/login")
}

func TestTheAdminPagesAreNotFoundWithoutAFacility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Get("/admin/facility/edit").AssertNotFound()
	client.ActingAs(&admin).Get("/admin/sauna-rooms").AssertNotFound()
}

func TestFacilityValidationMessagesAreInJapanese(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)

	client.ActingAs(member.User).Put("/admin/facility", facilityForm(url.Values{
		"name":      {""},
		"latitude":  {"abc"},
		"longitude": {"200"},
		"timezone":  {"Mars/Base"},
		"status":    {"closed"},
	})).
		AssertInvalidMessage("name", "施設名を入力してください。").
		AssertInvalidMessage("latitude", "緯度は数値で入力してください。").
		AssertInvalidMessage("longitude", "経度は-180から180までの値で入力してください。").
		AssertInvalidMessage("timezone", "タイムゾーンは正しいタイムゾーンの名前で入力してください。").
		AssertInvalidMessage("status", "公開の状態の値が正しくありません。")

	client.ActingAs(member.User).Put("/admin/facility", facilityForm(url.Values{"latitude": {"35.1234567"}})).
		AssertInvalidMessage("latitude", "緯度は小数点以下6桁までで入力してください。")
}
