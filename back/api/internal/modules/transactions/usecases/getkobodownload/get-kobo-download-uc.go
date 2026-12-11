package getkobodownload

import (
	"context"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getdownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
)

type GetKoboDownloadUC struct {
	resolveUser *resolvekobouser.ResolveKoboUserUC
	getDownload *getdownload.GetDownloadUC
}

func NewGetKoboDownloadUC(resolveUser *resolvekobouser.ResolveKoboUserUC, getDownload *getdownload.GetDownloadUC) *GetKoboDownloadUC {
	return &GetKoboDownloadUC{resolveUser: resolveUser, getDownload: getDownload}
}

// Execute returns a fresh download of one of the files of the code's user.
func (g *GetKoboDownloadUC) Execute(ctx context.Context, code string, sourceId string) (*models.SourceDownload, error) {
	userId, err := g.resolveUser.Execute(ctx, code)
	if err != nil {
		return nil, err
	}
	return g.getDownload.Execute(ctx, userId, sourceId)
}
