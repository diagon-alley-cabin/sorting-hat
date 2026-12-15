package requests

import (
	"github.com/diagon-alley-cabin/sorting-hat/api/core/constants"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/utils"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/golibs-starter/golib/web/response"
)

type Request interface {
	Validate(*validator.Validate) error
}

func Serialize[T Request](ctx *gin.Context, validator *validator.Validate, request T) bool {
	if err := ctx.ShouldBindWith(request, binding.FormMultipart); err != nil {
		response.WriteError(
			ctx.Writer,
			*utils.MakeException(constants.ErrorCode_BadRequest_CouldNotBindMultipartForm, err),
		)
		ctx.Abort()
		return false
	}

	if err := request.Validate(validator); err != nil {
		response.WriteError(
			ctx.Writer,
			*utils.MakeException(constants.ErrorCode_BadRequest_InvalidRequest, err),
		)
		ctx.Abort()
		return false
	}

	return true
}
