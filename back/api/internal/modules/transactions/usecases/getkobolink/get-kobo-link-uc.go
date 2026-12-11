package getkobolink

import (
	"context"
	"fmt"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
)

type GetKoboLinkUC struct {
	links ports.IKoboLinkRepository
	codec ports.IKoboCodec
}

func NewGetKoboLinkUC(links ports.IKoboLinkRepository, codec ports.IKoboCodec) *GetKoboLinkUC {
	return &GetKoboLinkUC{links: links, codec: codec}
}

// Execute returns the code of the user's current Kobo link.
func (g *GetKoboLinkUC) Execute(ctx context.Context, userId int) (string, error) {
	version, err := g.links.GetVersion(ctx, userId)
	if err != nil {
		return "", fmt.Errorf("get kobo link version: %w", err)
	}
	return g.codec.Encode(models.KoboLink{UserId: userId, Version: version})
}
