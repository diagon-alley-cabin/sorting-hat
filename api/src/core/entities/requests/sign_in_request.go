package requests

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

type SignInRequest struct {
	Username string `form:"username" validate:"required,max=64"`
	Password string `form:"password" validate:"required,min=8,max=72"`
}

func (r *SignInRequest) Validate(v *validator.Validate) error {
	if r == nil {
		return errors.New("SignInRequest cannot be nil")
	}
	return v.Struct(r)
}
