package dtos

import (
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
)

// SourceRowResponse is a source row without its owner and config, the same fields the websocket sends.
type SourceRowResponse struct {
	Id           string              `json:"id"`
	Title        string              `json:"title"`
	Author       string              `json:"author"`
	Filename     string              `json:"filename"`
	MD5          string              `json:"md5"`
	Kepubify     bool                `json:"kepubify"`
	IsRTL        bool                `json:"isRtl"`
	Join         bool                `json:"join"`
	Status       models.SourceStatus `json:"status"`
	ErrorMsg     *string             `json:"errorMsg"`
	Size         *int64              `json:"size"`
	IsFile       bool                `json:"isFile"`
	CreatedAt    time.Time           `json:"createdAt"`
	UpdatedAt    time.Time           `json:"updatedAt"`
	CompletedAt  *time.Time          `json:"completedAt"`
	ParentId     *string             `json:"parentId"`
	Position     int                 `json:"position"`
	IsResult     bool                `json:"isResult"`
	DownloadedAt *time.Time          `json:"downloadedAt"`
	// ExpiresAt is when a finished file stops being downloadable.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

func NewSourceRowResponse(s *models.Source) SourceRowResponse {
	return SourceRowResponse{
		Id:           s.Id,
		Title:        s.Title,
		Author:       s.Author,
		Filename:     s.Filename,
		MD5:          s.MD5,
		Kepubify:     s.Kepubify,
		IsRTL:        s.IsRTL,
		Join:         s.Join,
		Status:       s.Status,
		ErrorMsg:     s.ErrorMsg,
		Size:         s.Size,
		IsFile:       s.IsFile,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
		CompletedAt:  s.CompletedAt,
		ParentId:     s.ParentId,
		Position:     s.Position,
		IsResult:     s.IsResult,
		DownloadedAt: s.DownloadedAt,
		ExpiresAt:    s.ExpiresAt(),
	}
}
