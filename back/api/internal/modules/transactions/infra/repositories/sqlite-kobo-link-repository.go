package repositories

import (
	"context"
	"database/sql"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/datasources"
)

var _ ports.IKoboLinkRepository = (*SQLiteKoboLinkRepository)(nil)

type SQLiteKoboLinkRepository struct {
	db *sql.DB
}

func NewSQLiteKoboLinkRepository(db *sql.DB) *SQLiteKoboLinkRepository {
	return &SQLiteKoboLinkRepository{db: db}
}

func (r *SQLiteKoboLinkRepository) GetVersion(ctx context.Context, userId int) (int, error) {
	query := `
		INSERT INTO kobo_link (userId) VALUES (?)
		ON CONFLICT (userId) DO UPDATE SET version = version
		RETURNING version
	`
	var version int
	err := datasources.GetDB(ctx, r.db).QueryRowContext(ctx, query, userId).Scan(&version)
	return version, err
}

func (r *SQLiteKoboLinkRepository) Rotate(ctx context.Context, userId int) (int, error) {
	query := `
		INSERT INTO kobo_link (userId, version) VALUES (?, 2)
		ON CONFLICT (userId) DO UPDATE SET version = version + 1
		RETURNING version
	`
	var version int
	err := datasources.GetDB(ctx, r.db).QueryRowContext(ctx, query, userId).Scan(&version)
	return version, err
}
