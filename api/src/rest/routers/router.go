package routers

import (
	"time"

	"github.com/diagon-alley-cabin/sorting-hat/api/rest/controllers"
	"github.com/diagon-alley-cabin/sorting-hat/api/rest/middlewares"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/golibs-starter/golib"
	golibgin "github.com/golibs-starter/golib-gin"
	"github.com/golibs-starter/golib/web/actuator"
	"go.uber.org/fx"
)

type RegisterRoutersIn struct {
	fx.In
	App      *golib.App
	Engine   *gin.Engine
	Actuator *actuator.Endpoint

	JWTMiddleware *middlewares.JWTMiddleware

	AuthController *controllers.AuthController
	UserController *controllers.UserController
}

func RegisterHandlers(app *golib.App, engine *gin.Engine) {
	engine.Use(golibgin.InitContext())
	engine.Use(golibgin.WrapAll(app.Handlers())...)
	engine.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		MaxAge:       12 * time.Hour,
	}))
}

func RegisterGinRouters(p RegisterRoutersIn) {
	group := p.Engine.Group(p.App.Path())
	group.GET("/actuator/health", gin.WrapF(p.Actuator.Health))
	group.GET("/actuator/info", gin.WrapF(p.Actuator.Info))

	v1 := group.Group("/api/v1")

	auth := v1.Group("/auth")
	auth.POST("/sign-in", p.AuthController.SignIn)
	auth.POST("/refresh", p.AuthController.RefreshToken)

	users := v1.Group("/users")
	users.Use(p.JWTMiddleware.Verify())
	users.GET("/me", p.UserController.GetMe)
	users.POST("/me/password", p.UserController.ChangePassword)
}
