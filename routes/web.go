package routes

import (
	"github.com/bgdar/myBakery/app/facades"
	"github.com/bgdar/myBakery/app/http/controllers"
	"github.com/bgdar/myBakery/app/http/middleware"
	"github.com/goravel/framework/contracts/route"
)

func Web() {

	facades.Route().Static("public", "./public")

	baseController := controllers.NewBaseController()
	facades.Route().Get("/", baseController.Index)

	userController := controllers.NewUserController()
	facades.Route().Prefix("/user").Group(func(router route.Router) {

		// auth
		router.Get("/signIn", userController.SignInView).Name("user.signIn")
		router.Post("/signIn", userController.SignInPost).Name("user.signIn.post")
		router.Get("/signUp", userController.SignUpView).Name("user.signup")
		router.Post("/signUp", userController.SignUpPost).Name("user.signUp.post")

		router.Middleware(middleware.AuthUser()).Group(func(router route.Router) {
			router.Get("/", userController.Index).Name("user.index")
			router.Get("/profile", userController.Profile).Name("user.profile")
			router.Post("/logout", userController.LogoutPost).Name("user.logout")

		})

	})

	productController := controllers.NewProductController()
	facades.Route().Prefix("/product").Group(func(router route.Router) {
		router.Middleware(middleware.AuthUser()).Get("/", productController.Index).Name("product.index")
	})

	penjualanCOntroller := controllers.NewPenjualanController()
	facades.Route().Prefix("/penjualan").Group(func(router route.Router) {

		router.Middleware(middleware.AuthUser()).Get("/", penjualanCOntroller.Index).Name("penjualan.index")

	})

	// admin
	adminController := controllers.NewAdminController()
	facades.Route().Prefix("/admin").Group(func(router route.Router) {

		// auth
		router.Get("/signIn", adminController.SignInView).Name("admin.signIn")
		router.Post("/signIn", adminController.SignInPost).Name("admin.signIn.post")
		router.Get("/signUp", adminController.SignUpView).Name("admin.signUp")
		router.Post("/signUp", adminController.SignUpPost).Name("admin.signUp.post")

		router.Middleware(middleware.AuthAdmin()).Group(func(router route.Router) {
			router.Get("/", adminController.Index).Name("admin.index")
			router.Get("/profile", adminController.Profile).Name("admin.profile")
			router.Get("/settings", adminController.SettingsView).Name("admin.settings")
			router.Post("/logout", adminController.LogoutPost).Name("admin.logout")

		})

	})
}
