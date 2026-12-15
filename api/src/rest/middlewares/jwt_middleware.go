package middlewares

import (
	"strings"

	"github.com/diagon-alley-cabin/sorting-hat/api/core/constants"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/entities"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/properties"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/utils"
	"github.com/gin-gonic/gin"
	goValidator "github.com/go-playground/validator/v10"
	"github.com/golibs-starter/golib/web/response"
)

type JWTMiddleware struct {
	jwtSecret []byte
	validator *goValidator.Validate
}

func NewJWTMiddleware(props *properties.JWTProperties, validator *goValidator.Validate) *JWTMiddleware {
	return &JWTMiddleware{
		jwtSecret: []byte(props.Secret),
		validator: validator,
	}
}

// Verify requires a valid access token and puts the user into the gin context.
func (m *JWTMiddleware) Verify() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenParts := strings.Split(ctx.GetHeader("Authorization"), " ")
		if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
			response.WriteError(ctx.Writer, *utils.MakeException(
				constants.ErrorCode_Unauthorized_InvalidAuthHeader, "invalid authorization header"))
			ctx.Abort()
			return
		}

		claims, err := entities.ParseJWT(tokenParts[1], m.jwtSecret, m.validator, constants.JWT_TokenType_Access)
		if err != nil {
			response.WriteError(ctx.Writer, *utils.MakeException(constants.ErrorCode_Unauthorized_InvalidJWT, err))
			ctx.Abort()
			return
		}

		ctx.Set(constants.GinCtxKey_UserID, claims.UserID)
		ctx.Set(constants.GinCtxKey_Username, claims.Username)
		ctx.Next()
	}
}
