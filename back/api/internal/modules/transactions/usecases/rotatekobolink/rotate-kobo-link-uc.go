package rotatekobolink

import (
	"context"
	"fmt"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
)

type RotateKoboLinkUC struct {
	links ports.IKoboLinkRepository
	codec ports.IKoboCodec
}

func NewRotateKoboLinkUC(links ports.IKoboLinkRepository, codec ports.IKoboCodec) *RotateKoboLinkUC {
	return &RotateKoboLinkUC{links: links, codec: codec}
}

// Execute replaces the user's Kobo link with a new one and returns its code; the previous
// codes stop working.
func (r *RotateKoboLinkUC) Execute(ctx context.Context, userId int) (string, error) {
	version, err := r.links.Rotate(ctx, userId)
	if err != nil {
		return "", fmt.Errorf("rotate kobo link: %w", err)
	}
	return r.codec.Encode(models.KoboLink{UserId: userId, Version: version})
}
