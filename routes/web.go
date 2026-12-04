package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.Redirect("/dashboard")
	})
	route.Get("/dashboard", dashboard.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
