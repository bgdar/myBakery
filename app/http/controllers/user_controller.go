package controllers

import (
	// "github.com/bgdar/myBakery/app/facades"
	// "github.com/bgdar/myBakery/app/models"
	"fmt"
	"log"
	"time"

	"github.com/bgdar/myBakery/app/facades"
	"github.com/bgdar/myBakery/app/models"
	"github.com/goravel/framework/contracts/http"
)

type UserController struct{}

func NewUserController() *UserController {
	return &UserController{}
}

func (r *UserController) Index(ctx http.Context) http.Response {
	return ctx.Response().View().Make("user/index.html", map[string]any{
		"title": "User index ",
	})
}

func (r *UserController) Profile(ctx http.Context) http.Response {
	return ctx.Response().View().Make("user/profile.html", map[string]any{
		"title": "User Page",
	})
}

func (r *UserController) SignInView(ctx http.Context) http.Response {

	return ctx.Response().View().Make("user/signIn.html", map[string]any{
		"title": "Home | My Bakery",
		// "flash": ctx.Request().Session().Get("flash"), // ambil flash jika mau render jadi gak perlu refres halaman
	})

}

func (r *UserController) SignInPost(ctx http.Context) http.Response {

	log.Println("Route userssignIN post ")
	email := ctx.Request().Origin().FormValue("email")
	password := ctx.Request().Origin().FormValue("password")

	var user models.Users

	err := facades.Orm().
		Query().
		Table("users").
		Where("email = ?", email).
		First(&user)

	if err != nil {
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": "gagal mendapatkan data user",
		})
	}

	if !facades.Hash().Check(password, user.Password) {
		log.Println("password salah")
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": "password salah di user",
		})
	}

	token, err := facades.Auth(ctx).Login(&user)
	if err != nil {
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": "gagall mendpatkan token",
		})
	}

	ctx.Response().Cookie(http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		Secure:   false,
		HttpOnly: true,
	})
	return ctx.Response().Json(http.StatusOK, map[string]any{
		"status":    "error",
		"message":   "wellcome ",
		"redirect":  "/user/profile",
		"from_path": "/user/signIn",
	})
}

func (r *UserController) SignUpView(ctx http.Context) http.Response {

	return ctx.Response().View().Make("user/signUp.html", map[string]any{
		"title": "Home | My Bakery",
		// "flash": ctx.Request().Session().Get("flash"), // ambil flash jika mau render jadi gak perlu refres halaman
	})

}

func (r *UserController) SignUpPost(ctx http.Context) http.Response {

	log.Println("Route user sinUp post ")
	name := ctx.Request().Origin().FormValue("name")
	email := ctx.Request().Origin().FormValue("email")
	password := ctx.Request().Origin().FormValue("password")
	code_rendem := ctx.Request().Origin().FormValue("code_rendem")

	// Cek user sudah ada
	isUser, err := facades.Orm().Query().
		Table("users").
		Where("email", email).OrWhere("name", name).
		Exists()
	if err != nil {
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": "gagal mendapatkan data user ",
		})
	}
	log.Println("code rendem", code_rendem)

	if isUser {
		facades.Log().Info("User sudah ada")
		ctx.Request().Session().Flash("error", "User sudah terdaftar")
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": "user sudah terdaftar",
		})
	}

	// Hash password
	hashedPassword, err := facades.Hash().Make(password)
	if err != nil {
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": "gagal hashing password",
		})
	}
	var admin models.Admin
	// dapatkan admin id berdasarkan code rendem
	var err_admin = facades.DB().Table("admins").Where("code_rendem", code_rendem).First(&admin)
	if err_admin != nil {
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": "code rendem tidak di dapatkan , chat yout owner",
		})
	}

	log.Println("admin id", admin.ID)

	// Simpan user baru
	if err := facades.Orm().Query().Table("users").Create(map[string]any{
		"name":     name,
		"email":    email,
		"password": hashedPassword, // password
		"admin_id": admin.ID,
	}); err != nil {
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status":  "error",
			"message": fmt.Sprintf("gagal menyimpan user : %s", err),
		})
	}

	return ctx.Response().Json(http.StatusOK, http.Json{
		"status":    "error",
		"message":   "Register berhasil , silahkan login",
		"redirect":  "/user/signIn",
		"from_path": "/user/signUp",
	})
}
func (r *UserController) LogoutPost(ctx http.Context) http.Response {

	// 1. Ambil token dari cookie
	if err := facades.Auth(ctx).Logout(); err != nil {
		log.Println("Logout admin gagal", err)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"status":  "success",
		"message": "admin logout ",
	})

}
