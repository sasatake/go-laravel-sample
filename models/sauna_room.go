package models

import (
	"time"

	"go.laravel.com/model"
)

type SaunaKind string

const (
	SaunaDry     SaunaKind = "dry"
	SaunaSteam   SaunaKind = "steam"
	SaunaFinnish SaunaKind = "finnish"
)

var SaunaKinds = []SaunaKind{SaunaDry, SaunaSteam, SaunaFinnish}

type SaunaRoom struct {
	model.Model

	ID           int64     `json:"id"`
	FacilityID   int64     `json:"facility_id"`
	Name         string    `json:"name"`
	Kind         SaunaKind `json:"kind"`
	TemperatureC int       `json:"temperature_c"`
	Capacity     int       `json:"capacity"`
	SelfLoyly    bool      `json:"self_loyly"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Facility *Facility `json:"facility,omitzero" model:"belongs_to"`
}
