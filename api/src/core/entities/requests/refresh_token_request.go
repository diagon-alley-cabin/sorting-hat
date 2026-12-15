package requests

import "github.com/go-playground/validator/v10"

type RefreshTokenRequest struct {
	RefreshToken string `form:"refreshToken" validate:"required"`
}

func (r *RefreshTokenRequest) Validate(v *validator.Validate) error {
	return v.Struct(r)
}
