package repository

import "database/sql"

// postgresRepo is a small shared base for remove duplicate code.
type postgresRepo struct {
	db *sql.DB
}
