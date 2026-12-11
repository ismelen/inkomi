package getprofile

import (
	"context"

	"github.com/ismelen/inkomi/back/api/internal/modules/auth/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/domain/ports"
)

type GetProfileUC struct {
	users      ports.IUserRepository
	identities ports.IIdentityRepository
}

func NewGetProfileUC(users ports.IUserRepository, identities ports.IIdentityRepository) *GetProfileUC {
	return &GetProfileUC{users: users, identities: identities}
}

func (g *GetProfileUC) Execute(ctx context.Context, userId int) (*models.Profile, error) {
	user, err := g.users.GetById(ctx, userId)
	if err != nil {
		return nil, err
	}

	providers, err := g.identities.ListProviders(ctx, userId)
	if err != nil {
		return nil, err
	}

	return &models.Profile{User: user, Providers: providers}, nil
}
