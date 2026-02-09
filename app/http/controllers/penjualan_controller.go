package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type PenjualanController struct {
	// Dependent services
}

func NewPenjualanController() *PenjualanController {
	return &PenjualanController{
		// Inject services
	}
}

func (r *PenjualanController) Index(ctx http.Context) http.Response {
	return ctx.Response().View().Make("penjualan/index.html", map[string]any{
		"title": "penjualan",
	})
}

func (r *PenjualanController) Show(ctx http.Context) http.Response {
	return nil
}

func (r *PenjualanController) Store(ctx http.Context) http.Response {
	return nil
}

func (r *PenjualanController) Update(ctx http.Context) http.Response {
	return nil
}

func (r *PenjualanController) Destroy(ctx http.Context) http.Response {
	return nil
}
