package ports

import "context"

type IUserSettings interface {
	// GetFCMToken returns models.ErrFCMTokenNotFound when the user has no device registered.
	GetFCMToken(ctx context.Context, userId int) (string, error)
}
