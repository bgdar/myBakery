package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type ProductController struct {
	// Dependent services
}

func NewProductController() *ProductController {
	return &ProductController{
		// Inject services
	}
}

func (r *ProductController) Index(ctx http.Context) http.Response {
	return ctx.Response().View().Make("product/index.html", map[string]any{
		"title": "penjualan",
	})
}

func (r *ProductController) Show(ctx http.Context) http.Response {
	return nil
}

func (r *ProductController) Store(ctx http.Context) http.Response {
	return nil
}

func (r *ProductController) Update(ctx http.Context) http.Response {
	return nil
}

func (r *ProductController) Destroy(ctx http.Context) http.Response {
	return nil
}
