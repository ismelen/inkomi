package ports

import "context"

type IKoboLinkRepository interface {
	// GetVersion returns the current version of the user's link, creating it on first use.
	GetVersion(ctx context.Context, userId int) (int, error)
	// Rotate moves the user's link to a new version and returns it.
	Rotate(ctx context.Context, userId int) (int, error)
}
