package postgres

import "database/sql"

type Connection struct {
	DB *sql.DB
}

func NewConnection(driver, connString string) (*Connection, error) {
	db, err := sql.Open(
		driver,
		connString,
	)

	if err != nil {
		return nil, err
	}
	var conn = &Connection{db}
	return conn, nil
}
