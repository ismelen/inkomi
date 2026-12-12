package datasources_test

import (
	"path/filepath"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/datasources"
	"github.com/ismelen/inkomi/back/api/migrations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteDatasource_AddMissingColumns_OldSchema_AddsColumnsOnce(t *testing.T) {
	t.Parallel()

	// Arrange
	ds, err := datasources.NewSQLiteDatasource(
		filepath.Join(t.TempDir(), "old.db"),
		`CREATE TABLE source (id TEXT NOT NULL, title TEXT NOT NULL);
		INSERT INTO source (id, title) VALUES ('a', 'Dune');`,
	)
	require.NoError(t, err)
	defer ds.Close()

	// Act
	err = ds.AddMissingColumns(migrations.TransactionsColumns)
	require.NoError(t, err)
	errAgain := ds.AddMissingColumns(migrations.TransactionsColumns)

	// Assert
	assert.NoError(t, errAgain)
	var author, md5 string
	var downloadedAt *string
	err = ds.DB.QueryRow(`SELECT author, md5, downloadedAt FROM source WHERE id = 'a'`).Scan(&author, &md5, &downloadedAt)
	require.NoError(t, err)
	assert.Empty(t, author)
	assert.Empty(t, md5)
	assert.Nil(t, downloadedAt)
}

func TestSQLiteDatasource_AddMissingColumns_CurrentSchema_ChangesNothing(t *testing.T) {
	t.Parallel()

	// Arrange
	ds, err := datasources.NewSQLiteDatasource(filepath.Join(t.TempDir(), "new.db"), migrations.Transactions)
	require.NoError(t, err)
	defer ds.Close()

	// Act
	err = ds.AddMissingColumns(migrations.TransactionsColumns)

	// Assert
	assert.NoError(t, err)
}
