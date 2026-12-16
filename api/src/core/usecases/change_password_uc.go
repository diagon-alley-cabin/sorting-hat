package usecases

import (
	"errors"
	"time"

	"github.com/diagon-alley-cabin/sorting-hat/api/adapter/repositories"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/constants"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/requests"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/responses"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/properties"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/utils"
	"github.com/gin-gonic/gin"
	"github.com/golibs-starter/golib/exception"
	"github.com/golibs-starter/golib/log"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ChangePasswordUC changes the signed-in user's password. Refresh tokens issued before the change
// stop working (other sessions end within an access token's lifetime); the caller gets a new pair.
type ChangePasswordUC interface {
	Trigger(ctx *gin.Context, req requests.ChangePasswordRequest) (*responses.SignInResponse, *exception.Exception)
}

type changePasswordUC struct {
	userRepo  repositories.UserRepository
	jwtSecret []byte
}

func NewChangePasswordUC(userRepo repositories.UserRepository, jwtProps *properties.JWTProperties) ChangePasswordUC {
	return &changePasswordUC{userRepo: userRepo, jwtSecret: []byte(jwtProps.Secret)}
}

func (uc *changePasswordUC) Trigger(ctx *gin.Context, req requests.ChangePasswordRequest) (*responses.SignInResponse, *exception.Exception) {
	user, err := uc.userRepo.FindByID(ctx, ctx.GetUint(constants.GinCtxKey_UserID))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.MakeException(constants.ErrorCode_NotFound_UserNotFound, "user not found")
	}
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_DatabaseError, "internal error")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(req.CurrentPassword)) != nil {
		return nil, utils.MakeException(constants.ErrorCode_BadRequest_WrongCurrentPassword, "current password is incorrect")
	}
	if req.NewPassword == req.CurrentPassword {
		return nil, utils.MakeException(constants.ErrorCode_BadRequest_SamePassword, "new password must differ from the current one")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_DatabaseError, "internal error")
	}
	changedAt := time.Now()
	if err := uc.userRepo.UpdatePassword(ctx, user, string(hash), changedAt); err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_DatabaseError, "internal error")
	}
	user.HashedPassword = string(hash)
	user.PasswordChangedAt = &changedAt

	resp, err := issueTokenPair(uc.jwtSecret, user)
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_CouldNotMakeJWTSignedString, "internal error")
	}
	return resp, nil
}
