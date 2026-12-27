// Package admin holds what the facility admin handlers share.
package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Facility returns the current facility once the user is allowed to manage it.
func Facility(r *web.Request) (models.Facility, error) {
	facility, err := models.CurrentFacility(r)
	if err != nil {
		return facility, err
	}

	return facility, auth.Authorize(r, models.UpdateFacility(&facility))
}
