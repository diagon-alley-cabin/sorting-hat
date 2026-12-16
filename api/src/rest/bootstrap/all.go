package bootstrap

import (
	"github.com/diagon-alley-cabin/sorting-hat/api/adapter/repositories"
	coreProperties "github.com/diagon-alley-cabin/sorting-hat/api/core/properties"
	"github.com/diagon-alley-cabin/sorting-hat/api/core/usecases"
	"github.com/diagon-alley-cabin/sorting-hat/api/rest/controllers"
	"github.com/diagon-alley-cabin/sorting-hat/api/rest/middlewares"
	"github.com/diagon-alley-cabin/sorting-hat/api/rest/routers"
	"github.com/golibs-starter/golib"
	golibdata "github.com/golibs-starter/golib-data"
	golibgin "github.com/golibs-starter/golib-gin"
	golibsec "github.com/golibs-starter/golib-security"
	"go.uber.org/fx"
)

// All register all constructors for fx container
func All() fx.Option {
	return fx.Options(
		golib.AppOpt(),
		golib.PropertiesOpt(),
		golib.LoggingOpt(),
		golib.EventOpt(),
		golibgin.GinHttpServerOpt(),
		golib.ActuatorEndpointOpt(),
		golib.BuildInfoOpt(Version, CommitHash, BuildTime),
		golib.HttpClientOpt(),
		golibsec.SecuredHttpClientOpt(),
		golibdata.DatasourceOpt(),

		fx.Provide(NewValidator),

		golib.ProvideProps(coreProperties.NewJWTProperties),

		fx.Provide(repositories.NewUserRepository),

		fx.Provide(usecases.NewSignInUC),
		fx.Provide(usecases.NewRefreshTokenUC),
		fx.Provide(usecases.NewGetMeUC),
		fx.Provide(usecases.NewChangePasswordUC),

		fx.Provide(middlewares.NewJWTMiddleware),

		fx.Provide(controllers.NewAuthController),
		fx.Provide(controllers.NewUserController),

		fx.Invoke(routers.RegisterHandlers),
		fx.Invoke(routers.RegisterGinRouters),
		// Graceful shutdown.
		// OnStop hooks will run in reverse order.
		// golib.OnStopEventOpt() MUST be first
		golib.OnStopEventOpt(),
		golibgin.OnStopHttpServerOpt(),
	)
}
