package listkobofiles_test

import (
	"context"
	"testing"
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/listkobofiles"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/mocks"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var now = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func newUC(repo *mocks.MockSourceRepository) *listkobofiles.ListKoboFilesUC {
	resolve := resolvekobouser.NewResolveKoboUserUC(&mocks.MockKoboLinkRepository{}, &mocks.MockKoboCodec{})
	return listkobofiles.NewListKoboFilesUC(resolve, repo, func() time.Time { return now })
}

func TestListKoboFilesUC_Execute_ValidCode_FilesInsideTTL(t *testing.T) {
	t.Parallel()

	// Arrange
	recent, old := now.Add(-time.Hour), now.Add(-models.ResultTTL)
	var gotUser int
	var gotSince time.Time
	repo := &mocks.MockSourceRepository{
		ListDownloadableByUserIdFn: func(ctx context.Context, userId int, since time.Time) ([]models.Source, error) {
			gotUser, gotSince = userId, since
			return []models.Source{
				{Id: "a", IsFile: true, Status: models.SourceStatusSent, CompletedAt: &recent},
				{Id: "b", IsFile: true, Status: models.SourceStatusDone, CompletedAt: &old},
			}, nil
		},
	}

	// Act
	files, err := newUC(repo).Execute(context.Background(), "7.1")

	// Assert
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Equal(t, "a", files[0].Id)
	assert.Equal(t, 7, gotUser)
	assert.Equal(t, now.Add(-models.ResultTTL), gotSince)
}

func TestListKoboFilesUC_Execute_InvalidCode_ReturnsErrInvalidKoboCode(t *testing.T) {
	t.Parallel()

	// Arrange
	listed := false
	repo := &mocks.MockSourceRepository{
		ListDownloadableByUserIdFn: func(ctx context.Context, userId int, since time.Time) ([]models.Source, error) {
			listed = true
			return nil, nil
		},
	}

	// Act
	files, err := newUC(repo).Execute(context.Background(), "7.9")

	// Assert
	assert.ErrorIs(t, err, models.ErrInvalidKoboCode)
	assert.Nil(t, files)
	assert.False(t, listed)
}
