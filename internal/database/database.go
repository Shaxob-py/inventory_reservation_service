package database

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Connect(dataBaseURL string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", dataBaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(15)
	db.SetMaxIdleConns(7)

	return db, nil

}
