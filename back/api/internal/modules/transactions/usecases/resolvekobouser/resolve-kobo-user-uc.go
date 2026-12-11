package resolvekobouser

import (
	"context"
	"fmt"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
)

type ResolveKoboUserUC struct {
	links ports.IKoboLinkRepository
	codec ports.IKoboCodec
}

func NewResolveKoboUserUC(links ports.IKoboLinkRepository, codec ports.IKoboCodec) *ResolveKoboUserUC {
	return &ResolveKoboUserUC{links: links, codec: codec}
}

// Execute returns the user of a Kobo code, or models.ErrInvalidKoboCode when the code is
// forged or belongs to a link the user already replaced.
func (r *ResolveKoboUserUC) Execute(ctx context.Context, code string) (int, error) {
	link, err := r.codec.Decode(code)
	if err != nil {
		return 0, err
	}

	version, err := r.links.GetVersion(ctx, link.UserId)
	if err != nil {
		return 0, fmt.Errorf("get kobo link version: %w", err)
	}
	if version != link.Version {
		return 0, models.ErrInvalidKoboCode
	}
	return link.UserId, nil
}
