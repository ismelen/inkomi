package getkobodownload

import (
	"context"
	"log"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getdownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
)

type GetKoboDownloadUC struct {
	resolveUser *resolvekobouser.ResolveKoboUserUC
	getDownload *getdownload.GetDownloadUC
	sourceRepo  ports.ISourceRepository
}

func NewGetKoboDownloadUC(resolveUser *resolvekobouser.ResolveKoboUserUC, getDownload *getdownload.GetDownloadUC, sourceRepo ports.ISourceRepository) *GetKoboDownloadUC {
	return &GetKoboDownloadUC{resolveUser: resolveUser, getDownload: getDownload, sourceRepo: sourceRepo}
}

// Execute returns a fresh download of one of the files of the code's user and marks the file as
// downloaded; failing to mark it doesn't stop the download.
func (g *GetKoboDownloadUC) Execute(ctx context.Context, code string, sourceId string) (*models.SourceDownload, error) {
	userId, err := g.resolveUser.Execute(ctx, code)
	if err != nil {
		return nil, err
	}
	download, err := g.getDownload.Execute(ctx, userId, sourceId)
	if err != nil {
		return nil, err
	}
	if err := g.sourceRepo.MarkDownloaded(ctx, sourceId, userId); err != nil {
		log.Printf("mark %s downloaded: %v", sourceId, err)
	}
	return download, nil
}
