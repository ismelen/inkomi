package rotatekobolink_test

import (
	"context"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/mocks"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/rotatekobolink"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRotateKoboLinkUC_Execute_User_CodeOfNewVersion(t *testing.T) {
	t.Parallel()

	// Arrange
	rotated := 0
	links := &mocks.MockKoboLinkRepository{
		RotateFn: func(ctx context.Context, userId int) (int, error) {
			rotated = userId
			return 5, nil
		},
	}

	// Act
	code, err := rotatekobolink.NewRotateKoboLinkUC(links, &mocks.MockKoboCodec{}).Execute(context.Background(), 7)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "7.5", code)
	assert.Equal(t, 7, rotated)
}
