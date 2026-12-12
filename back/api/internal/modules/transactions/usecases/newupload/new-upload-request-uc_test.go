package newupload_test

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/require"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/mocks"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/newupload"
	"github.com/stretchr/testify/assert"
)

func TestNewUploadRequestUC_Execute_InvalidEreaderKey_ReturnsError(t *testing.T) {
	// Arrange
	uc := newupload.NewNewUploadRequestUC(
		&mocks.MockTxManager{},
		&mocks.MockSourceRepository{},
		&mocks.MockConfigRepository{},
		&mocks.MockCloudStorage{},
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)

	req := models.UploadRequest{
		EReaderKey: "INVALID_KEY",
	}

	// Act
	_, err := uc.Execute(context.Background(), req, 1)

	// Assert
	assert.Error(t, err, "expected error for invalid ereader key")
}

func TestNewUploadRequestUC_Execute_ValidRequest_ReturnsSources(t *testing.T) {
	// Arrange
	txManager := &mocks.MockTxManager{}
	sourceRepo := &mocks.MockSourceRepository{}
	configRepo := &mocks.MockConfigRepository{}
	cloudStorage := &mocks.MockCloudStorage{
		GetUrlFn: func(id string, filename string, size int64) (string, error) {
			return "http://example.com/" + id + "/" + filename, nil
		},
	}

	uc := newupload.NewNewUploadRequestUC(
		txManager,
		sourceRepo,
		configRepo,
		cloudStorage,
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)

	req := models.UploadRequest{
		EReaderKey: "K1",
		Sources: []models.UploadSource{
			{
				UploadItem: models.UploadItem{
					Title:    "Source 1",
					Filename: "test1.zip",
					Type:     models.SourceTypeFile,
				},
			},
		},
	}

	// Act
	sources, err := uc.Execute(context.Background(), req, 1)

	// Assert
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "http://example.com//test1.zip", sources[0].Url) // Id is empty because mock returns empty
}

func TestNewUploadRequestUC_Execute_WithConfigs_SavesConfigsAndSources(t *testing.T) {
	// Arrange
	txManager := &mocks.MockTxManager{}
	configHashCreated := ""
	configRepo := &mocks.MockConfigRepository{
		CreateFn: func(ctx context.Context, config *models.Config) (string, error) {
			configHashCreated = config.Hash
			return config.Hash, nil
		},
	}
	sourceRepo := &mocks.MockSourceRepository{}
	cloudStorage := &mocks.MockCloudStorage{}

	uc := newupload.NewNewUploadRequestUC(
		txManager,
		sourceRepo,
		configRepo,
		cloudStorage,
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)

	confKey := "conf1"
	req := models.UploadRequest{
		EReaderKey: "K1",
		Configs: map[string]models.UploadConfig{
			confKey: {
				Data: `{"ereaderKey":"K1"}`,
			},
		},
		Sources: []models.UploadSource{
			{
				UploadItem: models.UploadItem{
					Title:     "Source Config",
					Filename:  "test2.zip",
					Type:      models.SourceTypeFile,
					ConfigKey: &confKey,
				},
			},
		},
	}

	// Act
	_, err := uc.Execute(context.Background(), req, 1)

	// Assert
	assert.NoError(t, err)
	assert.NotEmpty(t, configHashCreated, "expected config to be saved and hash generated")
}

func TestNewUploadRequestUC_Execute_SourceWithItemsNotFolder_SetsFolderAsType(t *testing.T) {
	// Arrange
	uc := newupload.NewNewUploadRequestUC(
		&mocks.MockTxManager{},
		&mocks.MockSourceRepository{},
		&mocks.MockConfigRepository{},
		&mocks.MockCloudStorage{},
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)

	req := models.UploadRequest{
		EReaderKey: "K1",
		Sources: []models.UploadSource{
			{
				UploadItem: models.UploadItem{
					Type: models.SourceTypeFile,
				},
				Items: []models.UploadItem{
					{Type: models.SourceTypeFile},
				},
			},
		},
	}

	// Act
	srcs, err := uc.Execute(context.Background(), req, 1)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, srcs[0].Type, models.SourceTypeFolder)
}

func TestNewUploadRequestUC_Execute_ChildInheritsConfigHash_UsesParentHash(t *testing.T) {
	// Arrange
	txManager := &mocks.MockTxManager{}
	configRepo := &mocks.MockConfigRepository{
		CreateFn: func(ctx context.Context, config *models.Config) (string, error) {
			return config.Hash, nil
		},
	}

	var capturedChild *models.Source
	sourceRepo := &mocks.MockSourceRepository{
		CreateFn: func(ctx context.Context, source *models.Source) (string, error) {
			if source.ParentId != nil {
				capturedChild = source
			}
			return "some-id", nil
		},
	}
	cloudStorage := &mocks.MockCloudStorage{}

	uc := newupload.NewNewUploadRequestUC(
		txManager,
		sourceRepo,
		configRepo,
		cloudStorage,
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)

	parentConfKey := "parent-conf"
	req := models.UploadRequest{
		EReaderKey: "K1",
		Configs: map[string]models.UploadConfig{
			parentConfKey: {Data: `{"ereaderKey":"K1"}`},
		},
		Sources: []models.UploadSource{
			{
				UploadItem: models.UploadItem{
					Type:      models.SourceTypeFolder,
					ConfigKey: &parentConfKey,
				},
				Items: []models.UploadItem{
					{
						Type:     models.SourceTypeFile,
						Filename: "child.zip",
					},
				},
			},
		},
	}

	// Act
	_, err := uc.Execute(context.Background(), req, 1)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, capturedChild)
	assert.NotNil(t, capturedChild.ConfigKey)
}

func TestNewUploadRequestUC_Execute_ChildInheritsParentAttributes_MatchesParent(t *testing.T) {
	// Arrange
	txManager := &mocks.MockTxManager{}
	configRepo := &mocks.MockConfigRepository{}

	var capturedChild *models.Source
	sourceRepo := &mocks.MockSourceRepository{
		CreateFn: func(ctx context.Context, source *models.Source) (string, error) {
			if source.ParentId != nil {
				capturedChild = source
			}
			return "parent-id", nil
		},
	}
	cloudStorage := &mocks.MockCloudStorage{}

	uc := newupload.NewNewUploadRequestUC(
		txManager,
		sourceRepo,
		configRepo,
		cloudStorage,
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)

	req := models.UploadRequest{
		EReaderKey: "KoMT",
		Sources: []models.UploadSource{
			{
				ShouldJoin: true,
				UploadItem: models.UploadItem{
					Type:             models.SourceTypeFolder,
					ReadingDirection: models.ReadingDirectionRTL,
				},
				Items: []models.UploadItem{
					{
						Type: models.SourceTypeFile,
					},
				},
			},
		},
	}

	// Act
	_, err := uc.Execute(context.Background(), req, 1)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, capturedChild)
	assert.Equal(t, "parent-id", *capturedChild.ParentId)
	assert.True(t, capturedChild.Join)
	assert.True(t, capturedChild.IsRTL)
	assert.True(t, capturedChild.Kepubify)
}

func TestNewUploadRequestUC_Execute_FolderAndLibrary_EmptyUrl(t *testing.T) {
	// Arrange
	uc := newupload.NewNewUploadRequestUC(
		&mocks.MockTxManager{},
		&mocks.MockSourceRepository{},
		&mocks.MockConfigRepository{},
		&mocks.MockCloudStorage{
			GetUrlFn: func(id string, filename string, size int64) (string, error) {
				return "should-not-be-called", nil
			},
		},
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)

	req := models.UploadRequest{
		EReaderKey: "K1",
		Sources: []models.UploadSource{
			{
				UploadItem: models.UploadItem{
					Type: models.SourceTypeFolder,
				},
				Items: []models.UploadItem{
					{
						Type: models.SourceTypeLibrary,
					},
				},
			},
		},
	}

	// Act
	sources, err := uc.Execute(context.Background(), req, 1)

	// Assert
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Empty(t, sources[0].Url)
	assert.Len(t, sources[0].Items, 1)
	assert.Empty(t, sources[0].Items[0].Url)
}

func TestNewUploadRequestUC_Execute_JoinedFolder_ReservesItsPeak(t *testing.T) {
	// Arrange
	next := 0
	sourceRepo := &mocks.MockSourceRepository{
		CreateFn: func(ctx context.Context, source *models.Source) (string, error) {
			next++
			return fmt.Sprint("id-", next), nil
		},
	}
	var reserved []models.StorageReservation
	quota := &mocks.MockStorageQuota{ReserveFn: func(ctx context.Context, r []models.StorageReservation) error {
		reserved = r
		return nil
	}}
	opts := models.StorageEstimateOptions{EpubRatio: 1, Concurrency: 1}
	uc := newupload.NewNewUploadRequestUC(&mocks.MockTxManager{}, sourceRepo, &mocks.MockConfigRepository{}, &mocks.MockCloudStorage{}, quota, opts)
	size := int64(100)
	req := models.UploadRequest{
		EReaderKey: "K1",
		Sources: []models.UploadSource{{
			UploadItem: models.UploadItem{Title: "Folder", Filename: "Folder", Type: models.SourceTypeFolder},
			ShouldJoin: true,
			Items: []models.UploadItem{
				{Title: "1", Filename: "1.cbz", Type: models.SourceTypeFile, Size: &size},
				{Title: "2", Filename: "2.cbz", Type: models.SourceTypeFile, Size: &size},
			},
		}},
	}

	// Act
	_, err := uc.Execute(context.Background(), req, 7)

	// Assert: join peak = 200 of epubs + a 200 block
	require.NoError(t, err)
	require.Len(t, reserved, 1)
	assert.Equal(t, models.StorageReservation{RootId: "id-1", UserId: 7, Bytes: 400}, reserved[0])
}

func TestNewUploadRequestUC_Execute_NoSpace_ReturnsInsufficientStorage(t *testing.T) {
	// Arrange
	quota := &mocks.MockStorageQuota{ReserveFn: func(ctx context.Context, r []models.StorageReservation) error {
		return models.ErrInsufficientStorage
	}}
	uc := newupload.NewNewUploadRequestUC(&mocks.MockTxManager{}, &mocks.MockSourceRepository{}, &mocks.MockConfigRepository{}, &mocks.MockCloudStorage{}, quota, models.StorageEstimateOptions{})
	size := int64(100)
	req := models.UploadRequest{
		EReaderKey: "K1",
		Sources:    []models.UploadSource{{UploadItem: models.UploadItem{Title: "a", Filename: "a.cbz", Type: models.SourceTypeFile, Size: &size}}},
	}

	// Act
	_, err := uc.Execute(context.Background(), req, 7)

	// Assert
	assert.ErrorIs(t, err, models.ErrInsufficientStorage)
}

func TestNewUploadRequestUC_Execute_LibraryAndFile_KeepsAuthorAndLibraryMD5(t *testing.T) {
	// Arrange
	var created []models.Source
	uc := newupload.NewNewUploadRequestUC(
		&mocks.MockTxManager{},
		&mocks.MockSourceRepository{
			CreateFn: func(ctx context.Context, source *models.Source) (string, error) {
				created = append(created, *source)
				return fmt.Sprintf("id-%d", len(created)), nil
			},
		},
		&mocks.MockConfigRepository{},
		&mocks.MockCloudStorage{},
		&mocks.MockStorageQuota{},
		models.StorageEstimateOptions{},
	)
	size := int64(10)
	req := models.UploadRequest{
		EReaderKey: "K1",
		Sources: []models.UploadSource{
			{UploadItem: models.UploadItem{Type: models.SourceTypeLibrary, Title: "Dune", Author: "Frank Herbert", Filename: "0123456789abcdef0123456789abcdef"}},
			{UploadItem: models.UploadItem{Type: models.SourceTypeFile, Title: "Notes", Filename: "notes.epub", Size: &size}},
		},
	}

	// Act
	_, err := uc.Execute(context.Background(), req, 1)

	// Assert
	require.NoError(t, err)
	require.Len(t, created, 2)
	assert.Equal(t, "Frank Herbert", created[0].Author)
	assert.Equal(t, "0123456789abcdef0123456789abcdef", created[0].MD5)
	assert.Empty(t, created[1].Author)
	assert.Empty(t, created[1].MD5)
}
