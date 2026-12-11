package repositories_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/repositories"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func finishedAt(t *testing.T, db *sql.DB, id string, status models.SourceStatus, at time.Time) {
	t.Helper()

	_, err := db.Exec(`UPDATE source SET status = ?, completedAt = ? WHERE id = ?`, status, at.UTC().Format("2006-01-02 15:04:05"), id)
	require.NoError(t, err)
}

func TestSQLiteSourceRepository_ListDownloadableByUserId_Since_FinishedFilesNewestFirst(t *testing.T) {
	t.Parallel()

	// Arrange
	db := setupTestDB(t)
	defer db.Close()
	ctx := context.Background()
	repo := repositories.NewSQLiteSourceRepository(db)
	since := listBase.Add(-24 * time.Hour)

	create := func(userId int, filename string, isFile bool) string {
		id, err := repo.Create(ctx, &models.Source{UserId: userId, Filename: filename, IsFile: isFile})
		require.NoError(t, err)
		return id
	}
	older := create(1, "older.epub", true)
	finishedAt(t, db, older, models.SourceStatusSent, listBase.Add(-2*time.Hour))
	newer := create(1, "newer.epub", true)
	finishedAt(t, db, newer, models.SourceStatusDone, listBase.Add(-time.Hour))
	expired := create(1, "expired.epub", true)
	finishedAt(t, db, expired, models.SourceStatusSent, since.Add(-time.Minute))
	failed := create(1, "failed.epub", true)
	finishedAt(t, db, failed, models.SourceStatusFailed, listBase)
	folder := create(1, "folder", false)
	finishedAt(t, db, folder, models.SourceStatusDone, listBase)
	other := create(2, "other.epub", true)
	finishedAt(t, db, other, models.SourceStatusSent, listBase)

	// Act
	sources, err := repo.ListDownloadableByUserId(ctx, 1, since)

	// Assert
	require.NoError(t, err)
	got := make([]string, len(sources))
	for i, s := range sources {
		got[i] = s.Id
	}
	assert.Equal(t, []string{newer, older}, got)
}
