package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestMembersCanAddEditAndDeleteAWaterBath(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)

	client.ActingAs(member.User).Post("/admin/water-baths", url.Values{
		"name":          {"水風呂"},
		"temperature_c": {"15.5"},
		"depth_cm":      {"90"},
	}).
		AssertRedirect("/admin/water-baths").
		AssertFlash("status", "水風呂を追加しました。")

	client.AssertDatabaseHas("water_baths", db.Values{
		"facility_id":   member.FacilityID,
		"name":          "水風呂",
		"temperature_c": "15.5",
		"depth_cm":      90,
	})

	bath := client.Create(factories.WaterBath.For(member.Facility))
	path := "/admin/water-baths/" + strconv.FormatInt(bath.ID, 10)

	client.ActingAs(member.User).Get("/admin/water-baths").AssertOK().AssertPropCount("waterBaths", 2)
	client.ActingAs(member.User).Get(path+"/edit").AssertOK().AssertProp("waterBath.id", bath.ID)

	client.ActingAs(member.User).Put(path, url.Values{
		"name":          {"シングル"},
		"temperature_c": {"9"},
		"depth_cm":      {""},
	}).AssertRedirect("/admin/water-baths").AssertFlash("status", "水風呂を更新しました。")

	client.AssertDatabaseHas("water_baths", db.Values{"id": bath.ID, "name": "シングル", "depth_cm": nil})

	client.ActingAs(member.User).Delete(path).AssertRedirect("/admin/water-baths")
	client.AssertDatabaseMissing("water_baths", db.Values{"id": bath.ID})
}

func TestAnotherFacilitysWaterBathCannotBeChanged(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)
	elsewhere := client.Create(factories.WaterBath)
	path := "/admin/water-baths/" + strconv.FormatInt(elsewhere.ID, 10)

	client.ActingAs(member.User).Get(path + "/edit").AssertNotFound()
	client.ActingAs(member.User).Put(path, url.Values{"name": {"乗っ取り"}, "temperature_c": {"10"}}).AssertNotFound()
	client.ActingAs(member.User).Delete(path).AssertNotFound()

	client.AssertDatabaseHas("water_baths", db.Values{"id": elsewhere.ID, "name": elsewhere.Name})
}

func TestWaterBathValidationMessagesAreInJapanese(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)

	client.ActingAs(member.User).Post("/admin/water-baths", url.Values{
		"name":          {""},
		"temperature_c": {"15.25"},
		"depth_cm":      {"5"},
	}).
		AssertInvalidMessage("name", "名前を入力してください。").
		AssertInvalidMessage("temperature_c", "水温は小数点以下1桁までで入力してください。").
		AssertInvalidMessage("depth_cm", "深さは10から300までの値で入力してください。")

	client.AssertDatabaseCount("water_baths", 0)
}
