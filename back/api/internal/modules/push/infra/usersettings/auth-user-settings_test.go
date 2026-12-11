package usersettings_test

import (
	"context"
	"errors"
	"testing"

	authmodels "github.com/ismelen/inkomi/back/api/internal/modules/auth/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/push/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/push/infra/usersettings"
	"github.com/stretchr/testify/assert"
)

type getFCMTokenFn func(ctx context.Context, userId int) (string, error)

func (f getFCMTokenFn) Execute(ctx context.Context, userId int) (string, error) {
	return f(ctx, userId)
}

func TestAuthUserSettings_GetFCMToken_Cases(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	cases := []struct {
		name    string
		token   string
		err     error
		want    string
		wantErr error
	}{
		{"Registered device", "fcm", nil, "fcm", nil},
		{"Empty token", "", nil, "", models.ErrFCMTokenNotFound},
		{"Not found", "", authmodels.ErrFCMTokenNotFound, "", models.ErrFCMTokenNotFound},
		{"Unknown user", "", authmodels.ErrUserNotFound, "", models.ErrFCMTokenNotFound},
		{"Other error", "", boom, "", boom},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			settings := usersettings.NewAuthUserSettings(
				getFCMTokenFn(func(ctx context.Context, userId int) (string, error) { return tc.token, tc.err }),
			)

			// Act
			token, err := settings.GetFCMToken(context.Background(), 7)

			// Assert
			assert.Equal(t, tc.want, token)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
