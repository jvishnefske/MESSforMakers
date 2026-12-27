package models

import (
	"github.com/jmoiron/sqlx"
	// Registers the "postgres" driver that InitDB opens through database/sql.
	_ "github.com/lib/pq"
)

// InitDB connects to the database and checks the connection
func InitDB(dataSourceName string) (*sqlx.DB, error) {

	//open makes no connection yet; it fails only for an unknown driver
	db, err := sqlx.Open("postgres", dataSourceName)
	if err != nil {
		return nil, err
	}
	//force a connection and check that it works.
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
