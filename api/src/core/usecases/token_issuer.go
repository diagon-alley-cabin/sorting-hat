package usecases

import (
	"time"

	"github.com/diagon-alley-cabin/sorting-hat/api/adapter/models"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/constants"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/responses"
	"github.com/golang-jwt/jwt/v4"
)

func signToken(secret []byte, user *models.UserModel, tokenType string, now, expiresAt time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, entities.JWTClaims{
		UserID:    user.ID,
		Username:  user.Username,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    constants.JWT_Issuer,
			Subject:   constants.JWT_Subject,
		},
	})
	return token.SignedString(secret)
}

// issueTokenPair signs a fresh access + refresh token for user.
func issueTokenPair(secret []byte, user *models.UserModel) (*responses.SignInResponse, error) {
	now := time.Now()
	accessExp := now.Add(constants.JWT_AccessTokenTTL)
	refreshExp := now.Add(constants.JWT_RefreshTokenTTL)

	access, err := signToken(secret, user, constants.JWT_TokenType_Access, now, accessExp)
	if err != nil {
		return nil, err
	}
	refresh, err := signToken(secret, user, constants.JWT_TokenType_Refresh, now, refreshExp)
	if err != nil {
		return nil, err
	}
	return &responses.SignInResponse{
		AccessToken:                      access,
		RefreshToken:                     refresh,
		AccessTokenExpiredTimeInSeconds:  uint64(accessExp.Unix()),
		RefreshTokenExpiredTimeInSeconds: uint64(refreshExp.Unix()),
		User:                             toUserResponse(user),
	}, nil
}

func toUserResponse(user *models.UserModel) *responses.UserResponse {
	return &responses.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
	}
}
