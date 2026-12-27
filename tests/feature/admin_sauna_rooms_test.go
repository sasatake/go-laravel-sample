package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestMembersCanListTheFacilitySaunaRooms(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)
	first := client.Create(factories.SaunaRoom.For(member.Facility))
	client.Create(factories.SaunaRoom.For(member.Facility))
	client.Create(factories.SaunaRoom)

	client.ActingAs(member.User).Get("/admin/sauna-rooms").
		AssertOK().
		AssertInertia("admin/saunarooms/Index").
		AssertPropCount("saunaRooms", 2).
		AssertProp("saunaRooms.0.id", first.ID)
}

func TestMembersCanAddASaunaRoom(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember.State(factories.Staff))

	client.ActingAs(member.User).Get("/admin/sauna-rooms/create").AssertOK().AssertInertia("admin/saunarooms/Create")

	client.ActingAs(member.User).Post("/admin/sauna-rooms", url.Values{
		"name":          {"メインサウナ"},
		"kind":          {"finnish"},
		"temperature_c": {"92"},
		"capacity":      {"12"},
		"self_loyly":    {"on"},
	}).
		AssertRedirect("/admin/sauna-rooms").
		AssertFlash("status", "サウナ室を追加しました。")

	client.AssertDatabaseHas("sauna_rooms", db.Values{
		"facility_id":   member.FacilityID,
		"name":          "メインサウナ",
		"kind":          "finnish",
		"temperature_c": 92,
		"capacity":      12,
		"self_loyly":    true,
	})
}

func TestMembersCanEditAndDeleteASaunaRoom(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)
	room := client.Create(factories.SaunaRoom.For(member.Facility))
	path := "/admin/sauna-rooms/" + strconv.FormatInt(room.ID, 10)

	client.ActingAs(member.User).Get(path+"/edit").AssertOK().AssertProp("saunaRoom.id", room.ID)

	client.ActingAs(member.User).Put(path, url.Values{
		"name":          {"ドライサウナ"},
		"kind":          {"dry"},
		"temperature_c": {"100"},
		"capacity":      {"8"},
	}).AssertRedirect("/admin/sauna-rooms").AssertFlash("status", "サウナ室を更新しました。")

	client.AssertDatabaseHas("sauna_rooms", db.Values{"id": room.ID, "name": "ドライサウナ", "self_loyly": false})

	client.ActingAs(member.User).Delete(path).
		AssertRedirect("/admin/sauna-rooms").
		AssertFlash("status", "サウナ室を削除しました。")

	client.AssertDatabaseMissing("sauna_rooms", db.Values{"id": room.ID})
}

func TestAnotherFacilitysSaunaRoomCannotBeChanged(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)
	elsewhere := client.Create(factories.SaunaRoom)
	path := "/admin/sauna-rooms/" + strconv.FormatInt(elsewhere.ID, 10)

	client.ActingAs(member.User).Get(path + "/edit").AssertNotFound()
	client.ActingAs(member.User).Put(path, url.Values{
		"name": {"乗っ取り"}, "kind": {"dry"}, "temperature_c": {"90"}, "capacity": {"5"},
	}).AssertNotFound()
	client.ActingAs(member.User).Delete(path).AssertNotFound()

	client.AssertDatabaseHas("sauna_rooms", db.Values{"id": elsewhere.ID, "name": elsewhere.Name})
}

func TestNonMembersCannotChangeSaunaRooms(t *testing.T) {
	client := tests.New(t)
	facility := client.Create(factories.Facility)
	room := client.Create(factories.SaunaRoom.For(facility))
	other := client.Create(factories.User)

	client.ActingAs(&other).Get("/admin/sauna-rooms").AssertForbidden()
	client.ActingAs(&other).Delete("/admin/sauna-rooms/" + strconv.FormatInt(room.ID, 10)).AssertForbidden()

	client.AssertDatabaseHas("sauna_rooms", db.Values{"id": room.ID})
}

func TestSaunaRoomValidationMessagesAreInJapanese(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)

	client.ActingAs(member.User).Post("/admin/sauna-rooms", url.Values{
		"name":          {""},
		"kind":          {"sento"},
		"temperature_c": {"200"},
		"capacity":      {"many"},
	}).
		AssertInvalidMessage("name", "名前を入力してください。").
		AssertInvalidMessage("kind", "種類の値が正しくありません。").
		AssertInvalidMessage("temperature_c", "設定温度は40から130までの値で入力してください。").
		AssertInvalidMessage("capacity", "定員は数値で入力してください。")

	client.AssertDatabaseCount("sauna_rooms", 0)
}
