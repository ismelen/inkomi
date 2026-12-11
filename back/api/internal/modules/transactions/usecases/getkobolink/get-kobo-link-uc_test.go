package getkobolink_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobolink"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetKoboLinkUC_Execute_User_CodeOfCurrentVersion(t *testing.T) {
	t.Parallel()

	// Arrange
	links := &mocks.MockKoboLinkRepository{
		GetVersionFn: func(ctx context.Context, userId int) (int, error) { return 4, nil },
	}

	// Act
	code, err := getkobolink.NewGetKoboLinkUC(links, &mocks.MockKoboCodec{}).Execute(context.Background(), 7)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "7.4", code)
}

func TestGetKoboLinkUC_Execute_RepositoryFails_ReturnsError(t *testing.T) {
	t.Parallel()

	// Arrange
	links := &mocks.MockKoboLinkRepository{
		GetVersionFn: func(ctx context.Context, userId int) (int, error) { return 0, errors.New("db down") },
	}

	// Act
	code, err := getkobolink.NewGetKoboLinkUC(links, &mocks.MockKoboCodec{}).Execute(context.Background(), 7)

	// Assert
	assert.Error(t, err)
	assert.Empty(t, code)
}
