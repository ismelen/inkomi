package mocks

import "context"

type MockKoboLinkRepository struct {
	GetVersionFn func(ctx context.Context, userId int) (int, error)
	RotateFn     func(ctx context.Context, userId int) (int, error)
}

func (m *MockKoboLinkRepository) GetVersion(ctx context.Context, userId int) (int, error) {
	if m.GetVersionFn != nil {
		return m.GetVersionFn(ctx, userId)
	}
	return 1, nil
}

func (m *MockKoboLinkRepository) Rotate(ctx context.Context, userId int) (int, error) {
	if m.RotateFn != nil {
		return m.RotateFn(ctx, userId)
	}
	return 2, nil
}
