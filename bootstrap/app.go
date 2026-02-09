package bootstrap

import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	// "github.com/goravel/framework/contracts/foundation/configuration"
	"github.com/goravel/framework/foundation"

	// "github.com/bgdar/myBakery/app/http/middleware"
	"github.com/bgdar/myBakery/config"
	"github.com/bgdar/myBakery/routes"
)

func Boot() contractsfoundation.Application {
	return foundation.Setup().
		WithMigrations(Migrations).
		// // custume middleare global yang akan di akses setiap route tampa declarasi
		// WithMiddleware(func(handler configuration.Middleware) {
		// 	handler.Append(
		// 		middleware.AuthUser(),
		// 		middleware.AuthAdmin(),
		// 	)
		// }).
		WithRouting(func() {
			routes.Web()
			routes.Grpc()
		}).
		WithProviders(Providers).
		WithConfig(config.Boot).
		Create()
}
