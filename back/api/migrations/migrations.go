package migrations

import _ "embed"

//go:embed users.sql
var Users string

//go:embed transactions.sql
var Transactions string

//go:embed joins.sql
var Joins string

//go:embed wishlist.sql
var Wishlist string

// Column is a column added to a table after the table was first created: databases made before
// it get it with ALTER TABLE.
type Column struct {
	Table      string
	Name       string
	Definition string
}

// TransactionsColumns are the columns of Transactions added since its first version.
var TransactionsColumns = []Column{
	{Table: "source", Name: "author", Definition: "TEXT NOT NULL DEFAULT ''"},
	{Table: "source", Name: "md5", Definition: "TEXT NOT NULL DEFAULT ''"},
	{Table: "source", Name: "downloadedAt", Definition: "DATETIME"},
}
