package handlers

import (
	"embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/dtos"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobodownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobolink"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/listkobofiles"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/rotatekobolink"
	"github.com/ismelen/inkomi/back/api/internal/platform/httpauth"
)

//go:embed templates/kobo.html
var templates embed.FS

var koboTemplate = template.Must(template.ParseFS(templates, "templates/kobo.html"))

// KoboHandler serves the link of the user's Kobo page and the page itself: a read only list of
// the user's recent files, opened in the Kobo browser without signing in.
type KoboHandler struct {
	getLinkUC     *getkobolink.GetKoboLinkUC
	rotateLinkUC  *rotatekobolink.RotateKoboLinkUC
	listFilesUC   *listkobofiles.ListKoboFilesUC
	getDownloadUC *getkobodownload.GetKoboDownloadUC
	publicURL     string
	now           func() time.Time
}

// NewKoboHandler builds the links on publicURL or, when it's empty, on the address the request
// came to.
func NewKoboHandler(
	getLinkUC *getkobolink.GetKoboLinkUC,
	rotateLinkUC *rotatekobolink.RotateKoboLinkUC,
	listFilesUC *listkobofiles.ListKoboFilesUC,
	getDownloadUC *getkobodownload.GetKoboDownloadUC,
	publicURL string,
	now func() time.Time,
) *KoboHandler {
	return &KoboHandler{
		getLinkUC:     getLinkUC,
		rotateLinkUC:  rotateLinkUC,
		listFilesUC:   listFilesUC,
		getDownloadUC: getDownloadUC,
		publicURL:     strings.TrimRight(publicURL, "/"),
		now:           now,
	}
}

// HandleGetLink serves GET /uploads/kobo-link.
func (k *KoboHandler) HandleGetLink(w http.ResponseWriter, r *http.Request) (*dtos.KoboLinkResponse, error) {
	token, _ := httpauth.GetUserClaims(r.Context())

	code, err := k.getLinkUC.Execute(r.Context(), token.Id)
	if err != nil {
		return nil, err
	}
	return dtos.NewKoboLinkResponse(k.baseURL(r), code), nil
}

// HandleRotateLink serves POST /uploads/kobo-link/rotate: a new link, and the old one stops working.
func (k *KoboHandler) HandleRotateLink(w http.ResponseWriter, r *http.Request) (*dtos.KoboLinkResponse, error) {
	token, _ := httpauth.GetUserClaims(r.Context())

	code, err := k.rotateLinkUC.Execute(r.Context(), token.Id)
	if err != nil {
		return nil, err
	}
	log.Printf("kobo link rotated user %d", token.Id)
	return dtos.NewKoboLinkResponse(k.baseURL(r), code), nil
}

// HandlePage serves GET /k/{code}.
func (k *KoboHandler) HandlePage(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	files, err := k.listFilesUC.Execute(r.Context(), code)
	if err != nil {
		k.fail(w, r, err)
		return
	}

	setPrivateHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := dtos.NewKoboPage(dtos.KoboLang(r.Header.Get("Accept-Language")), code, files, k.now())
	if err := koboTemplate.Execute(w, page); err != nil {
		log.Printf("render kobo page: %v", err)
	}
}

// HandleDownload serves GET /k/{code}/d/{sourceId}: a redirect to a fresh download url, so the
// page never holds urls that expired while it was open.
func (k *KoboHandler) HandleDownload(w http.ResponseWriter, r *http.Request) {
	download, err := k.getDownloadUC.Execute(r.Context(), chi.URLParam(r, "code"), chi.URLParam(r, "sourceId"))
	if err != nil {
		k.fail(w, r, err)
		return
	}

	setPrivateHeaders(w)
	http.Redirect(w, r, download.Url, http.StatusFound)
}

// fail answers a bare 404 for anything the code doesn't give access to, so the page reveals
// nothing about other users or links.
func (k *KoboHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	setPrivateHeaders(w)
	switch {
	case errors.Is(err, models.ErrInvalidKoboCode),
		errors.Is(err, models.ErrSourceNotFound),
		errors.Is(err, models.ErrSourceNotReady),
		errors.Is(err, models.ErrFileNotAvailable):
		http.NotFound(w, r)
	case errors.Is(err, models.ErrSourceExpired):
		http.Error(w, "expired", http.StatusGone)
	default:
		log.Printf("%s kobo: %v", r.Method, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func (k *KoboHandler) baseURL(r *http.Request) string {
	if k.publicURL != "" {
		return k.publicURL
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func setPrivateHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
