package datasources

import (
	"fmt"

	"github.com/ismelen/inkomi/back/api/migrations"
)

// AddMissingColumns adds the columns a database created with an older schema doesn't have yet.
func (ds *SQLiteDatasource) AddMissingColumns(columns []migrations.Column) error {
	existing := map[string]map[string]bool{}
	for _, c := range columns {
		if existing[c.Table] == nil {
			names, err := ds.columnsOf(c.Table)
			if err != nil {
				return err
			}
			existing[c.Table] = names
		}
		if existing[c.Table][c.Name] {
			continue
		}
		query := fmt.Sprintf(`ALTER TABLE %q ADD COLUMN %q %s`, c.Table, c.Name, c.Definition)
		if _, err := ds.DB.Exec(query); err != nil {
			return fmt.Errorf("add column %s.%s: %w", c.Table, c.Name, err)
		}
		existing[c.Table][c.Name] = true
	}
	return nil
}

func (ds *SQLiteDatasource) columnsOf(table string) (map[string]bool, error) {
	rows, err := ds.DB.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return nil, fmt.Errorf("columns of %s: %w", table, err)
	}
	defer rows.Close()

	names := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("columns of %s: %w", table, err)
		}
		names[name] = true
	}
	return names, rows.Err()
}
