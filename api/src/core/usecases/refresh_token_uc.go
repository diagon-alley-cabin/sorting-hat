package usecases

import (
	"errors"
	"time"

	"github.com/diagon-alley-cabin/sorting-hat/api/adapter/repositories"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/constants"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/requests"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/responses"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/properties"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golibs-starter/golib/exception"
	"github.com/golibs-starter/golib/log"
	"gorm.io/gorm"
)

type RefreshTokenUC interface {
	Trigger(ctx *gin.Context, req requests.RefreshTokenRequest) (*responses.SignInResponse, *exception.Exception)
}

type refreshTokenUC struct {
	userRepo  repositories.UserRepository
	validator *validator.Validate
	jwtSecret []byte
}

func NewRefreshTokenUC(
	userRepo repositories.UserRepository,
	validator *validator.Validate,
	jwtProps *properties.JWTProperties,
) RefreshTokenUC {
	return &refreshTokenUC{
		userRepo:  userRepo,
		validator: validator,
		jwtSecret: []byte(jwtProps.Secret),
	}
}

// Trigger exchanges a valid refresh token for a new access + refresh token pair.
func (uc *refreshTokenUC) Trigger(ctx *gin.Context, req requests.RefreshTokenRequest) (*responses.SignInResponse, *exception.Exception) {
	claims, err := entities.ParseJWT(req.RefreshToken, uc.jwtSecret, uc.validator, constants.JWT_TokenType_Refresh)
	if err != nil {
		return nil, utils.MakeException(constants.ErrorCode_Unauthorized_InvalidJWT, err)
	}

	// Re-read the user so deleted users cannot keep refreshing.
	user, err := uc.userRepo.FindByID(ctx, claims.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.MakeException(constants.ErrorCode_Unauthorized_InvalidJWT, "user no longer exists")
	}
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_DatabaseError, "internal error")
	}

	// A password change signs out every session that started before it.
	// iat has whole seconds, so compare against the change truncated to the second.
	if user.PasswordChangedAt != nil && claims.IssuedAt != nil &&
		claims.IssuedAt.Time.Before(user.PasswordChangedAt.Truncate(time.Second)) {
		return nil, utils.MakeException(constants.ErrorCode_Unauthorized_InvalidJWT, "password changed, sign in again")
	}

	resp, err := issueTokenPair(uc.jwtSecret, user)
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_CouldNotMakeJWTSignedString, "internal error")
	}
	return resp, nil
}
