package dtos_test

import (
	"testing"
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/dtos"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewKoboPage_Sources_MapsAuthorSizeAndDownloaded(t *testing.T) {
	t.Parallel()

	// Arrange
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	completedAt := now.Add(-2 * time.Hour)
	size := int64(3 << 20)
	sources := []models.Source{
		{Id: "a", Title: "Dune", Author: "Frank Herbert", Filename: "dune.epub", Size: &size, IsFile: true, Status: models.SourceStatusSent, CompletedAt: &completedAt, DownloadedAt: &now},
		{Id: "b", Filename: "notes.epub", IsFile: true, Status: models.SourceStatusDone, CompletedAt: &completedAt},
	}

	// Act
	page := dtos.NewKoboPage("en", "7.1", sources, now)

	// Assert
	require.Len(t, page.Files, 2)
	assert.Equal(t, dtos.KoboFile{
		Title:       "Dune",
		Author:      "Frank Herbert",
		Size:        "3.0 MB",
		Expires:     "expires in 22 h",
		Downloaded:  true,
		DownloadURL: "/k/7.1/d/a",
	}, page.Files[0])
	assert.Equal(t, "notes.epub", page.Files[1].Title)
	assert.Empty(t, page.Files[1].Author)
	assert.False(t, page.Files[1].Downloaded)
}
