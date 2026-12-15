package properties

import (
	"github.com/golibs-starter/golib/config"
)

// JWTProperties holds the HS256 secret shared with services that verify our tokens.
type JWTProperties struct {
	Secret string `validate:"required,min=32"`
}

func NewJWTProperties(loader config.Loader) (*JWTProperties, error) {
	props := JWTProperties{}
	err := loader.Bind(&props)
	return &props, err
}

func (t *JWTProperties) Prefix() string {
	return "app.jwt"
}
