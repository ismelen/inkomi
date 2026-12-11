package mocks

import (
	"context"

	"github.com/ismelen/inkomi/back/api/internal/modules/push/domain/models"
)

type MockUserSettings struct {
	GetFCMTokenFn func(ctx context.Context, userId int) (string, error)
}

func (m *MockUserSettings) GetFCMToken(ctx context.Context, userId int) (string, error) {
	if m.GetFCMTokenFn != nil {
		return m.GetFCMTokenFn(ctx, userId)
	}
	return "", models.ErrFCMTokenNotFound
}
