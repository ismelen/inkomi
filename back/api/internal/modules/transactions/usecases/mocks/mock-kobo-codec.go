package mocks

import (
	"fmt"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
)

// MockKoboCodec encodes a link as "userId.version" unless its functions are set.
type MockKoboCodec struct {
	EncodeFn func(link models.KoboLink) (string, error)
	DecodeFn func(code string) (models.KoboLink, error)
}

func (m *MockKoboCodec) Encode(link models.KoboLink) (string, error) {
	if m.EncodeFn != nil {
		return m.EncodeFn(link)
	}
	return fmt.Sprintf("%d.%d", link.UserId, link.Version), nil
}

func (m *MockKoboCodec) Decode(code string) (models.KoboLink, error) {
	if m.DecodeFn != nil {
		return m.DecodeFn(code)
	}
	var link models.KoboLink
	if _, err := fmt.Sscanf(code, "%d.%d", &link.UserId, &link.Version); err != nil {
		return models.KoboLink{}, models.ErrInvalidKoboCode
	}
	return link, nil
}
