package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type BaseController struct {
	// Dependent services
}

func NewBaseController() *BaseController {
	return &BaseController{
		// Inject services
	}
}

func (r *BaseController) Index(ctx http.Context) http.Response {
	return ctx.Response().View().Make("base/index.html", map[string]any{
		"title": "Home | My Bakery",
	})
}
