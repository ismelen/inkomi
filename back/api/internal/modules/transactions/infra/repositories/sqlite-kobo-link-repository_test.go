package repositories_test

import (
	"context"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/repositories"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteKoboLinkRepository_GetVersionAndRotate_Version(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	repo := repositories.NewSQLiteKoboLinkRepository(setupTestDB(t))

	// Act
	first, err := repo.GetVersion(ctx, 7)
	require.NoError(t, err)
	again, err := repo.GetVersion(ctx, 7)
	require.NoError(t, err)
	rotated, err := repo.Rotate(ctx, 7)
	require.NoError(t, err)
	afterRotate, err := repo.GetVersion(ctx, 7)
	require.NoError(t, err)
	rotatedNew, err := repo.Rotate(ctx, 8)
	require.NoError(t, err)

	// Assert
	assert.Equal(t, 1, first)
	assert.Equal(t, 1, again)
	assert.Equal(t, 2, rotated)
	assert.Equal(t, 2, afterRotate)
	assert.Equal(t, 2, rotatedNew)
}
