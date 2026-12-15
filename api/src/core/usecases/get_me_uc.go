package usecases

import (
	"errors"

	"github.com/diagon-alley-cabin/sorting-hat/api/adapter/repositories"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/constants"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/responses"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/utils"
	"github.com/gin-gonic/gin"
	"github.com/golibs-starter/golib/exception"
	"github.com/golibs-starter/golib/log"
	"gorm.io/gorm"
)

type GetMeUC interface {
	Trigger(ctx *gin.Context) (*responses.UserResponse, *exception.Exception)
}

type getMeUC struct {
	userRepo repositories.UserRepository
}

func NewGetMeUC(userRepo repositories.UserRepository) GetMeUC {
	return &getMeUC{userRepo: userRepo}
}

func (uc *getMeUC) Trigger(ctx *gin.Context) (*responses.UserResponse, *exception.Exception) {
	user, err := uc.userRepo.FindByID(ctx, ctx.GetUint(constants.GinCtxKey_UserID))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.MakeException(constants.ErrorCode_NotFound_UserNotFound, "user not found")
	}
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_DatabaseError, "internal error")
	}
	return toUserResponse(user), nil
}
