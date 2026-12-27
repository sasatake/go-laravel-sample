package models

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type WaterBath struct {
	model.Model

	ID           int64           `json:"id"`
	FacilityID   int64           `json:"facility_id"`
	Name         string          `json:"name"`
	TemperatureC numeric.Decimal `json:"temperature_c"`
	DepthCm      *int            `json:"depth_cm"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Facility *Facility `json:"facility,omitzero" model:"belongs_to"`
}
