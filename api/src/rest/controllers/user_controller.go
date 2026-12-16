package controllers

import (
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/requests"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/usecases"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golibs-starter/golib/web/response"
)

type UserController struct {
	validator        *validator.Validate
	getMeUC          usecases.GetMeUC
	changePasswordUC usecases.ChangePasswordUC
}

func NewUserController(
	validator *validator.Validate,
	getMeUC usecases.GetMeUC,
	changePasswordUC usecases.ChangePasswordUC,
) *UserController {
	return &UserController{validator: validator, getMeUC: getMeUC, changePasswordUC: changePasswordUC}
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

// ChangePassword
// @Summary Change the signed-in user's password; returns a new token pair
// @Description Refresh tokens issued before the change stop working, signing out other sessions.
// @Tags UserController
// @Accept mpfd
// @Produce json
// @Security BearerAuth
// @Param request formData requests.ChangePasswordRequest false "ChangePasswordRequest"
// @Success 200 {object} response.Response{data=responses.SignInResponse}
// @Failure 400002 {object} response.Response "invalid request"
// @Failure 400003 {object} response.Response "current password is incorrect"
// @Failure 400004 {object} response.Response "new password must differ from the current one"
// @Failure 401002 {object} response.Response "invalid jwt"
// @Router /api/v1/users/me/password [post]
func (c *UserController) ChangePassword(ctx *gin.Context) {
	var request requests.ChangePasswordRequest
	if !requests.Serialize(ctx, c.validator, &request) {
		return
	}
	resp, ex := c.changePasswordUC.Trigger(ctx, request)
	if ex != nil {
		response.WriteError(ctx.Writer, *ex)
		ctx.Abort()
		return
	}
	response.Write(ctx.Writer, response.Ok(resp))
	ctx.Abort()
}
