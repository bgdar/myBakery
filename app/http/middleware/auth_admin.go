package middleware

import (
	"log"

	"github.com/bgdar/myBakery/app/facades"
	"github.com/goravel/framework/contracts/http"
)

func AuthAdmin() http.Middleware {
	return func(ctx http.Context) {

		log.Println("AuthAdmin middleware running")

		// 1. Ambil token dari cookie
		token := ctx.Request().Cookie("token", "")
		if token == "" {
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{
				"status":  "error",
				"message": "Token tidak ditemukan, silakan login",
			})
			return
		}
		log.Println("token : ", token)

		// 2. Parse token
		payload, err := facades.Auth(ctx).Parse(token)
		if err != nil {
			facades.Log().Error("Token invalid:", err)
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{
				"status":  "error",
				"message": "Token tidak valid, silakan login ulang",
			})
			return
		}

		// 3. Pastikan guard = admins
		if payload.Guard != "admins" {
			facades.Log().Warning("Token bukan guard admins")
			ctx.Response().Json(http.StatusForbidden, map[string]any{
				"status":  "error",
				"message": "Akses ditolak, bukan admin",
			})
			return
		}

		// 4. Pastikan admin login
		if !facades.Auth(ctx).Guard("admins").Check() {
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{
				"status":  "error",
				"message": "Admin belum login",
			})
			return
		}

		// 5. Lanjut ke controller
		ctx.Request().Next()
	}
}
