package dtos

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
)

// KoboPage is what the Kobo page template renders, already in the reader's language.
type KoboPage struct {
	Lang    string
	Text    KoboTexts
	Files   []KoboFile
	SelfURL string
}

type KoboFile struct {
	Title       string
	Author      string
	Size        string
	Expires     string
	Downloaded  bool
	DownloadURL string
}

type KoboTexts struct {
	Title      string
	Intro      string
	Empty      string
	Refresh    string
	Download   string
	Downloaded string
}

var koboTexts = map[string]KoboTexts{
	"es": {
		Title:      "Inkomi · Descargas",
		Intro:      "Toca el botón de descarga de un libro. Cada archivo está disponible durante 24 h desde que termina.",
		Empty:      "No hay archivos para descargar. Los envíos terminados en las últimas 24 h aparecerán aquí.",
		Refresh:    "Actualizar",
		Download:   "Descargar",
		Downloaded: "Descargado",
	},
	"en": {
		Title:      "Inkomi · Downloads",
		Intro:      "Tap a book's download button. Each file is available for 24 h after it finishes.",
		Empty:      "There is nothing to download. Uploads finished in the last 24 h will show up here.",
		Refresh:    "Refresh",
		Download:   "Download",
		Downloaded: "Downloaded",
	},
}

// KoboLang picks the page language from an Accept-Language header: Spanish or English.
func KoboLang(acceptLanguage string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(acceptLanguage)), "es") {
		return "es"
	}
	return "en"
}

func NewKoboPage(lang, code string, sources []models.Source, now time.Time) *KoboPage {
	page := &KoboPage{
		Lang:    lang,
		Text:    koboTexts[lang],
		Files:   make([]KoboFile, 0, len(sources)),
		SelfURL: "/k/" + url.PathEscape(code),
	}
	for i := range sources {
		s := &sources[i]
		title := s.Title
		if title == "" {
			title = s.Filename
		}
		page.Files = append(page.Files, KoboFile{
			Title:       title,
			Author:      s.Author,
			Size:        formatSize(s.Size),
			Expires:     formatExpires(lang, s.ExpiresAt(), now),
			Downloaded:  s.DownloadedAt != nil,
			DownloadURL: page.SelfURL + "/d/" + url.PathEscape(s.Id),
		})
	}
	return page
}

func formatSize(size *int64) string {
	if size == nil || *size <= 0 {
		return ""
	}
	return fmt.Sprintf("%.1f MB", float64(*size)/(1<<20))
}

func formatExpires(lang string, expiresAt *time.Time, now time.Time) string {
	if expiresAt == nil {
		return ""
	}
	hours := int(expiresAt.Sub(now).Hours())
	switch {
	case lang == "es" && hours < 1:
		return "caduca en menos de 1 h"
	case lang == "es":
		return fmt.Sprintf("caduca en %d h", hours)
	case hours < 1:
		return "expires in less than 1 h"
	default:
		return fmt.Sprintf("expires in %d h", hours)
	}
}
