package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/handlers"
)

// SetupKoboRoutes registers the public, read only Kobo page: the code in the path is the only
// credential, so it answers GET and nothing else.
func SetupKoboRoutes(api chi.Router, handler *handlers.KoboHandler, middlewares ...func(http.Handler) http.Handler) {
	api.Route("/k/{code}", func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/", handler.HandlePage)
		r.Get("/d/{sourceId}", handler.HandleDownload)
	})
}
