package controllers

import (
	"github.com/diagon-alley-cabin/sorting-hat/api/core/usecases"
	"github.com/gin-gonic/gin"
	"github.com/golibs-starter/golib/web/response"
)

type UserController struct {
	getMeUC usecases.GetMeUC
}

func NewUserController(getMeUC usecases.GetMeUC) *UserController {
	return &UserController{getMeUC: getMeUC}
}

// GetMe
// @Summary Get the signed-in user
// @Tags UserController
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=responses.UserResponse}
// @Failure 401002 {object} response.Response "invalid jwt"
// @Router /api/v1/users/me [get]
func (c *UserController) GetMe(ctx *gin.Context) {
	resp, ex := c.getMeUC.Trigger(ctx)
	if ex != nil {
		response.WriteError(ctx.Writer, *ex)
		ctx.Abort()
		return
	}

	response.Write(ctx.Writer, response.Ok(resp))
	ctx.Abort()
}
