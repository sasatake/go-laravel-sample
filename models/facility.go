package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type FacilityStatus string

const (
	FacilityDraft     FacilityStatus = "draft"
	FacilityPublished FacilityStatus = "published"
)

type Facility struct {
	model.Model

	ID             int64           `json:"id"`
	Slug           string          `json:"slug"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	Address        string          `json:"address"`
	Latitude       numeric.Decimal `json:"latitude"`
	Longitude      numeric.Decimal `json:"longitude"`
	Timezone       string          `json:"timezone" db:",default"`
	HasOutdoorRest bool            `json:"has_outdoor_rest"`
	Status         FacilityStatus  `json:"status" db:",default"`
	CoverImagePath *string         `json:"cover_image_path"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	Members    []FacilityMember `json:"members,omitzero" model:"has_many"`
	SaunaRooms []SaunaRoom      `json:"sauna_rooms,omitzero" model:"has_many"`
	WaterBaths []WaterBath      `json:"water_baths,omitzero" model:"has_many"`
}

// CurrentFacility returns the facility the application serves. Until facilities
// are chosen by URL slug, that is the only (first) facility...
func CurrentFacility(ctx context.Context) (Facility, error) {
	return model.Query[Facility]().OrderBy("id").First(ctx)
}

func ViewFacility(facility *Facility) auth.GuestAbility[User] {
	return func(ctx context.Context, user *User) error {
		if facility.Status == FacilityPublished {
			return nil
		}
		if user == nil {
			return auth.DenyAsNotFound()
		}
		if user.IsAdmin {
			return nil
		}

		member, err := isMember(ctx, facility, user)
		if err != nil {
			return err
		}
		if !member {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func UpdateFacility(facility *Facility) auth.Ability[User] {
	return orAdmin(func(ctx context.Context, user *User) error {
		member, err := isMember(ctx, facility, user)
		if err != nil {
			return err
		}

		return auth.Allow(member)
	})
}

func orAdmin(ability auth.Ability[User]) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.IsAdmin {
			return nil
		}

		return ability(ctx, user)
	}
}

func isMember(ctx context.Context, facility *Facility, user *User) (bool, error) {
	return model.Query[FacilityMember]().
		WhereEq("facility_id", facility.ID).
		WhereEq("user_id", user.ID).
		Exists(ctx)
}
