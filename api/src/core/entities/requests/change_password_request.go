package requests

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

type ChangePasswordRequest struct {
	CurrentPassword string `form:"currentPassword" validate:"required,max=72"`
	NewPassword     string `form:"newPassword" validate:"required,min=8,max=72"`
}

func (r *ChangePasswordRequest) Validate(v *validator.Validate) error {
	if r == nil {
		return errors.New("ChangePasswordRequest cannot be nil")
	}
	return v.Struct(r)
}
