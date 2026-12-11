package ports

import "github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"

type IKoboCodec interface {
	Encode(link models.KoboLink) (string, error)
	// Decode returns models.ErrInvalidKoboCode when the code wasn't made by Encode with the same key.
	Decode(code string) (models.KoboLink, error)
}
