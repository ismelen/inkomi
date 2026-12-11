package listkobofiles

import (
	"context"
	"fmt"
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
)

type ListKoboFilesUC struct {
	resolveUser *resolvekobouser.ResolveKoboUserUC
	sourceRepo  ports.ISourceRepository
	now         func() time.Time
}

func NewListKoboFilesUC(resolveUser *resolvekobouser.ResolveKoboUserUC, sourceRepo ports.ISourceRepository, now func() time.Time) *ListKoboFilesUC {
	return &ListKoboFilesUC{resolveUser: resolveUser, sourceRepo: sourceRepo, now: now}
}

// Execute returns the files of the code's user that can still be downloaded, newest first.
func (l *ListKoboFilesUC) Execute(ctx context.Context, code string) ([]models.Source, error) {
	userId, err := l.resolveUser.Execute(ctx, code)
	if err != nil {
		return nil, err
	}

	now := l.now()
	sources, err := l.sourceRepo.ListDownloadableByUserId(ctx, userId, now.Add(-models.ResultTTL))
	if err != nil {
		return nil, fmt.Errorf("list kobo files: %w", err)
	}

	files := make([]models.Source, 0, len(sources))
	for _, s := range sources {
		if s.IsDownloadable() && !s.IsExpired(now) {
			files = append(files, s)
		}
	}
	return files, nil
}
