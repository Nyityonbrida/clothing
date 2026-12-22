package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func ConnectDB() (*sql.DB, error) {
	database, err := sql.Open("sqlite", "./backend/db/clothing.db")
	if err != nil {
		return nil, err
	}
	if err := database.Ping(); err != nil {
		return nil, err
	}
	return database, nil
}
func CreateProductsTable(database *sql.DB) error {
	query := `
   CREATE TABLE  IF NOT EXISTS products (
   id INTEGER PRIMARY KEY AUTOINCREMENT,
   name TEXT NOT NULL,
   price REAL NOT NULL,
   currency TEXT NOT NULL
);
`
	_, err := database.Exec(query)
	if err != nil {
		return err
	}
	return nil
}
func InsertProduct(database *sql.DB, name string, price float64, currency string) error {
	query := `
	INSERT INTO products (name, price, currency)
	VALUES (?,?,?);
	`
	_, err := database.Exec(query, name, price, currency)
	if err != nil {
		return err
	}
	return nil
}
