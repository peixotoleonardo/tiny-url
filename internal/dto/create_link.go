package dto

import (
	"time"

	"github.com/peixotoleonardo/tiny-url/internal/validate"
)

type CreateTinyLinkDTO struct {
	URL       string     `json:"url"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func (c CreateTinyLinkDTO) Validate() error {
	if c.URL == "" {
		return validate.NewValidationError([]validate.FieldError{
			validate.NewIsRequired("url"),
		})
	}

	return nil
}
