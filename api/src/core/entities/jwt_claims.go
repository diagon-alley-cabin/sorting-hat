package entities

import (
	"errors"
	"fmt"

	"github.com/diagon-alley-cabin/sorting-hat/api/core/constants"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v4"
)

type JWTClaims struct {
	UserID    uint   `json:"userId" validate:"required"`
	Username  string `json:"username" validate:"required"`
	TokenType string `json:"tokenType" validate:"required,oneof=access refresh"`
	jwt.RegisteredClaims
}

func (j *JWTClaims) Validate(v *validator.Validate, expectedTokenType string) error {
	if err := v.Struct(j); err != nil {
		return err
	}
	if j.Issuer != constants.JWT_Issuer {
		return errors.New("invalid issuer")
	}
	if j.Subject != constants.JWT_Subject {
		return errors.New("invalid subject")
	}
	if j.TokenType != expectedTokenType {
		return fmt.Errorf("expected %s token", expectedTokenType)
	}
	return nil
}

// ParseJWT verifies signature, expiry and claims of a sorting-hat token.
func ParseJWT(tokenString string, secret []byte, v *validator.Validate, expectedTokenType string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&JWTClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return secret, nil
		},
	)
	if err != nil || !token.Valid {
		return nil, errors.New("invalid jwt")
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return nil, errors.New("malformed jwt")
	}
	if err := claims.Validate(v, expectedTokenType); err != nil {
		return nil, err
	}
	return claims, nil
}
