package controllers

import (
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities/requests"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/usecases"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golibs-starter/golib/web/response"
)

type AuthController struct {
	validator      *validator.Validate
	signInUC       usecases.SignInUC
	refreshTokenUC usecases.RefreshTokenUC
}

func NewAuthController(
	validator *validator.Validate,
	signInUC usecases.SignInUC,
	refreshTokenUC usecases.RefreshTokenUC,
) *AuthController {
	return &AuthController{
		validator:      validator,
		signInUC:       signInUC,
		refreshTokenUC: refreshTokenUC,
	}
}

// SignIn
// @Summary Sign in with username and password
// @Tags AuthController
// @Accept  mpfd
// @Produce  json
// @Param    request	formData requests.SignInRequest	false "SignInRequest"
// @Success 200 {object} response.Response{data=responses.SignInResponse}
// @Failure 400001 {object} response.Response "could not bind multipart form"
// @Failure 400002 {object} response.Response "invalid request"
// @Failure 401004 {object} response.Response "wrong username or password"
// @Failure 500001 {object} response.Response "internal error"
// @Router /api/v1/auth/sign-in [post]
func (c *AuthController) SignIn(ctx *gin.Context) {
	var request requests.SignInRequest
	if !requests.Serialize(ctx, c.validator, &request) {
		return
	}

	resp, ex := c.signInUC.Trigger(ctx, request)
	if ex != nil {
		response.WriteError(ctx.Writer, *ex)
		ctx.Abort()
		return
	}

	response.Write(ctx.Writer, response.Ok(resp))
	ctx.Abort()
}

// RefreshToken
// @Summary Exchange a refresh token for a new token pair
// @Tags AuthController
// @Accept mpfd
// @Produce json
// @Param request formData requests.RefreshTokenRequest false "RefreshTokenRequest"
// @Success 200 {object} response.Response{data=responses.SignInResponse}
// @Failure 400001 {object} response.Response "could not bind multipart form"
// @Failure 400002 {object} response.Response "invalid request"
// @Failure 401002 {object} response.Response "invalid jwt"
// @Failure 500001 {object} response.Response "internal error"
// @Router /api/v1/auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var request requests.RefreshTokenRequest
	if !requests.Serialize(ctx, c.validator, &request) {
		return
	}

	resp, ex := c.refreshTokenUC.Trigger(ctx, request)
	if ex != nil {
		response.WriteError(ctx.Writer, *ex)
		ctx.Abort()
		return
	}

	response.Write(ctx.Writer, response.Ok(resp))
	ctx.Abort()
}
