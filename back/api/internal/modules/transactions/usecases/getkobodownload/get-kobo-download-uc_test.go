package getkobodownload_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getdownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobodownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/mocks"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newUC() *getkobodownload.GetKoboDownloadUC {
	return newUCWithRepo(&mocks.MockSourceRepository{})
}

func newUCWithRepo(repo *mocks.MockSourceRepository) *getkobodownload.GetKoboDownloadUC {
	repo.GetByIdAndUserIdFn = func(ctx context.Context, id string, userId int) (*models.Source, error) {
		if id != "s" || userId != 7 {
			return nil, models.ErrSourceNotFound
		}
		return &models.Source{Id: "s", Filename: "dune.kepub.epub", IsFile: true, Status: models.SourceStatusSent}, nil
	}
	cloud := &mocks.MockCloudStorage{
		CheckFn: func(id, filename string) bool { return true },
		GetDownloadUrlFn: func(id, filename string) (string, time.Time, error) {
			return "https://r2/" + id + "/" + filename, time.Time{}, nil
		},
	}
	resolve := resolvekobouser.NewResolveKoboUserUC(&mocks.MockKoboLinkRepository{}, &mocks.MockKoboCodec{})
	return getkobodownload.NewGetKoboDownloadUC(resolve, getdownload.NewGetDownloadUC(repo, cloud, time.Now), repo)
}

func TestGetKoboDownloadUC_Execute_OwnFile_ReturnsUrl(t *testing.T) {
	t.Parallel()

	// Act
	download, err := newUC().Execute(context.Background(), "7.1", "s")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "https://r2/s/dune.kepub.epub", download.Url)
}

func TestGetKoboDownloadUC_Execute_Rejected_ReturnsError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		code     string
		sourceId string
		err      error
	}{
		{"Replaced code", "7.2", "s", models.ErrInvalidKoboCode},
		{"File of another user", "8.1", "s", models.ErrSourceNotFound},
		{"Unknown file", "7.1", "x", models.ErrSourceNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			download, err := newUC().Execute(context.Background(), tc.code, tc.sourceId)

			// Assert
			assert.ErrorIs(t, err, tc.err)
			assert.Nil(t, download)
		})
	}
}

func TestGetKoboDownloadUC_Execute_OwnFile_MarksDownloaded(t *testing.T) {
	t.Parallel()

	// Arrange
	var mu sync.Mutex
	var marked []string
	repo := &mocks.MockSourceRepository{
		MarkDownloadedFn: func(ctx context.Context, id string, userId int) error {
			mu.Lock()
			defer mu.Unlock()
			marked = append(marked, id)
			return nil
		},
	}

	// Act
	_, err := newUCWithRepo(repo).Execute(context.Background(), "7.1", "s")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"s"}, marked)
}

func TestGetKoboDownloadUC_Execute_MarkFails_StillReturnsUrl(t *testing.T) {
	t.Parallel()

	// Arrange
	repo := &mocks.MockSourceRepository{
		MarkDownloadedFn: func(ctx context.Context, id string, userId int) error {
			return errors.New("disk full")
		},
	}

	// Act
	download, err := newUCWithRepo(repo).Execute(context.Background(), "7.1", "s")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "https://r2/s/dune.kepub.epub", download.Url)
}

func TestGetKoboDownloadUC_Execute_Rejected_MarksNothing(t *testing.T) {
	t.Parallel()

	// Arrange
	marked := false
	repo := &mocks.MockSourceRepository{
		MarkDownloadedFn: func(ctx context.Context, id string, userId int) error {
			marked = true
			return nil
		},
	}

	// Act
	_, err := newUCWithRepo(repo).Execute(context.Background(), "7.1", "x")

	// Assert
	require.Error(t, err)
	assert.False(t, marked)
}
