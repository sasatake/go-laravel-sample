package models

import (
	"time"

	"go.laravel.com/model"
)

type MemberRole string

const (
	RoleOwner MemberRole = "owner"
	RoleStaff MemberRole = "staff"
)

type FacilityMember struct {
	model.Model

	ID         int64      `json:"id"`
	FacilityID int64      `json:"facility_id"`
	UserID     int64      `json:"user_id"`
	Role       MemberRole `json:"role"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Facility *Facility `json:"facility,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}
