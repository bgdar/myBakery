package middleware

import (
	"log"

	"github.com/bgdar/myBakery/app/facades"
	"github.com/goravel/framework/contracts/http"
)

func AuthUser() http.Middleware {
	return func(ctx http.Context) {

		log.Println("AuthUser middleware running")

		// 1. Ambil token dari cookie
		token := ctx.Request().Cookie("token", "")
		if token == "" {
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{
				"status":  "error",
				"message": "token tidak ditemukan, silakan login",
			})
			ctx.Request().Abort()
			return
		}
		log.Println("Token didapat")

		// 2. Parse token
		payload, err := facades.Auth(ctx).Parse(token)
		if err != nil {
			facades.Log().Error("Token invalid:", err)
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{
				"status":  "error",
				"message": "token tidak valid, silakan login",
			})
			ctx.Request().Abort()
			return
		}
		log.Println("Token berhasil di-parse")

		// 3. Pastikan guard = users
		if payload.Guard != "users" {
			facades.Log().Warning("Token bukan user")
			ctx.Response().Json(http.StatusForbidden, map[string]any{
				"status":  "error",
				"message": "akses ditolak untuk role ini",
			})
			ctx.Request().Abort()
			return
		}

		// 4. Jangan izinkan admin masuk area user
		if facades.Auth(ctx).Guard("admins").Check() {
			ctx.Response().Json(http.StatusForbidden, map[string]any{
				"status":  "error",
				"message": "admin tidak diperbolehkan masuk area user",
			})
			ctx.Request().Abort()
			return
		}

		// 5. Pastikan user login
		if !facades.Auth(ctx).Guard("users").Check() {
			ctx.Response().Json(http.StatusUnauthorized, map[string]any{
				"status":  "error",
				"message": "user belum login",
			})
			ctx.Request().Abort()
			return
		}

		// 6. Lanjut ke controller
		ctx.Request().Next()
	}
}
