package routes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/handlers"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/routes"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getdownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobodownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobolink"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/listkobofiles"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/mocks"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/rotatekobolink"
	"github.com/stretchr/testify/assert"
)

var koboNow = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

// newKoboServer serves user 7, whose link is at version 1, with one finished file "s".
func newKoboServer(t *testing.T) http.Handler {
	t.Helper()

	completedAt := koboNow.Add(-time.Hour)
	size := int64(3 << 20)
	file := models.Source{Id: "s", UserId: 7, Title: "Dune <1>", Author: "Frank Herbert", Filename: "dune.kepub.epub", Size: &size, IsFile: true, Status: models.SourceStatusSent, CompletedAt: &completedAt}
	repo := &mocks.MockSourceRepository{
		GetByIdAndUserIdFn: func(ctx context.Context, id string, userId int) (*models.Source, error) {
			if id != file.Id || userId != file.UserId {
				return nil, models.ErrSourceNotFound
			}
			return &file, nil
		},
		ListDownloadableByUserIdFn: func(ctx context.Context, userId int, since time.Time) ([]models.Source, error) {
			if userId != file.UserId {
				return nil, nil
			}
			return []models.Source{file}, nil
		},
	}
	cloud := &mocks.MockCloudStorage{
		CheckFn: func(id, filename string) bool { return true },
		GetDownloadUrlFn: func(id, filename string) (string, time.Time, error) {
			return "https://r2.example/" + id + "/" + filename, koboNow.Add(15 * time.Minute), nil
		},
	}
	now := func() time.Time { return koboNow }
	links, codec := &mocks.MockKoboLinkRepository{}, &mocks.MockKoboCodec{}
	resolve := resolvekobouser.NewResolveKoboUserUC(links, codec)
	handler := handlers.NewKoboHandler(
		getkobolink.NewGetKoboLinkUC(links, codec),
		rotatekobolink.NewRotateKoboLinkUC(links, codec),
		listkobofiles.NewListKoboFilesUC(resolve, repo, now),
		getkobodownload.NewGetKoboDownloadUC(resolve, getdownload.NewGetDownloadUC(repo, cloud, now), repo),
		"https://inkomi.example",
		now,
	)

	r := chi.NewRouter()
	routes.SetupKoboRoutes(r, handler)
	return r
}

func TestSetupKoboRoutes_Requests_Status(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		method   string
		path     string
		status   int
		location string
	}{
		{"Page", http.MethodGet, "/k/7.1", http.StatusOK, ""},
		{"Page with trailing slash", http.MethodGet, "/k/7.1/", http.StatusOK, ""},
		{"Page of an old link", http.MethodGet, "/k/7.0", http.StatusNotFound, ""},
		{"Page of a forged code", http.MethodGet, "/k/garbage", http.StatusNotFound, ""},
		{"Download", http.MethodGet, "/k/7.1/d/s", http.StatusFound, "https://r2.example/s/dune.kepub.epub"},
		{"Download of another user's file", http.MethodGet, "/k/8.1/d/s", http.StatusNotFound, ""},
		{"Download of an unknown file", http.MethodGet, "/k/7.1/d/x", http.StatusNotFound, ""},
		{"Write", http.MethodPost, "/k/7.1", http.StatusMethodNotAllowed, ""},
		{"Delete", http.MethodDelete, "/k/7.1/d/s", http.StatusMethodNotAllowed, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			server := newKoboServer(t)
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			// Act
			server.ServeHTTP(rec, req)

			// Assert
			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			assert.Equal(t, tc.location, rec.Header().Get("Location"))
			if tc.method == http.MethodGet {
				assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			}
		})
	}
}

func TestSetupKoboRoutes_Page_ListsFilesEscaped(t *testing.T) {
	t.Parallel()

	// Arrange
	server := newKoboServer(t)
	req := httptest.NewRequest(http.MethodGet, "/k/7.1", nil)
	req.Header.Set("Accept-Language", "es-ES,es;q=0.9")
	rec := httptest.NewRecorder()

	// Act
	server.ServeHTTP(rec, req)

	// Assert
	body := rec.Body.String()
	assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	assert.Contains(t, body, `href="/k/7.1/d/s"`)
	assert.Contains(t, body, "Dune &lt;1&gt;")
	assert.Contains(t, body, `<span class="meta">Frank Herbert · 3.0 MB</span>`)
	assert.Contains(t, body, "caduca en 23 h")
	assert.NotContains(t, body, "Descargado")
	assert.Contains(t, body, `<html lang="es">`)
}
