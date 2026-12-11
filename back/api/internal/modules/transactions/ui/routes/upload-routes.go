package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/dtos"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/handlers"
	requtil "github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/requtils"
)

func SetupUploadRoutes(api chi.Router, handler *handlers.UploadsHandler, kobo *handlers.KoboHandler) {
	r := chi.NewRouter()
	api.Mount("/uploads", r)

	r.Get("/", requtil.Wrap(handler.HandleList))
	r.Get("/kobo-link", requtil.Wrap(kobo.HandleGetLink))
	r.Post("/kobo-link/rotate", requtil.Wrap(kobo.HandleRotateLink))
	r.Post("/request", requtil.Wrap[[]dtos.SourceDTO](handler.HandleNewRequest))
	r.Patch("/done/{sourceId}", requtil.Wrap(handler.HandleOnComplete))
	r.Get("/{sourceId}/download", requtil.Wrap(handler.HandleDownload))
	r.Post("/{sourceId}/retry", requtil.Wrap(handler.HandleRetry))
	r.Post("/{sourceId}/cancel", requtil.Wrap(handler.HandleCancel))
}
