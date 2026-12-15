package usecases

import (
	"errors"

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

type SignInUC interface {
	Trigger(ctx *gin.Context, req requests.SignInRequest) (*responses.SignInResponse, *exception.Exception)
}

type signInUC struct {
	userRepo  repositories.UserRepository
	jwtSecret []byte
	dummyHash []byte
}

func NewSignInUC(userRepo repositories.UserRepository, jwtProps *properties.JWTProperties) (SignInUC, error) {
	// Compared against when the username does not exist, so both paths cost one bcrypt check.
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("sorting-hat-dummy-password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &signInUC{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtProps.Secret),
		dummyHash: dummyHash,
	}, nil
}

func (uc *signInUC) Trigger(ctx *gin.Context, req requests.SignInRequest) (*responses.SignInResponse, *exception.Exception) {
	user, err := uc.userRepo.FindByUsername(ctx, req.Username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_DatabaseError, "internal error")
	}

	hash := uc.dummyHash
	if user != nil {
		hash = []byte(user.HashedPassword)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil || user == nil {
		return nil, utils.MakeException(constants.ErrorCode_Unauthorized_WrongCredentials, "wrong username or password")
	}

	resp, err := issueTokenPair(uc.jwtSecret, user)
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return nil, utils.MakeException(constants.ErrorCode_InternalError_CouldNotMakeJWTSignedString, "internal error")
	}
	return resp, nil
}
