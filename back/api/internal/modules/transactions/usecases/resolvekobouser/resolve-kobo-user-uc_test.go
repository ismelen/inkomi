package resolvekobouser_test

import (
	"context"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/mocks"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
	"github.com/stretchr/testify/assert"
)

func TestResolveKoboUserUC_Execute_Code_Result(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		code   string
		userId int
		err    error
	}{
		{"Current version", "7.3", 7, nil},
		{"Replaced version", "7.2", 0, models.ErrInvalidKoboCode},
		{"Forged", "garbage", 0, models.ErrInvalidKoboCode},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			links := &mocks.MockKoboLinkRepository{
				GetVersionFn: func(ctx context.Context, userId int) (int, error) { return 3, nil },
			}

			// Act
			userId, err := resolvekobouser.NewResolveKoboUserUC(links, &mocks.MockKoboCodec{}).Execute(context.Background(), tc.code)

			// Assert
			assert.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.userId, userId)
		})
	}
}
