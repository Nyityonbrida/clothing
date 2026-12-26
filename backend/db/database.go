package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type Product struct {
	ID       int
	Name     string
	Price    float64
	Currency string
}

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
func InsertProduct(database *sql.DB, name string, price float64, currency string) (int64, error) {
	query := `
	INSERT INTO products (name, price, currency)
	VALUES (?,?,?);
	`
	result, err := database.Exec(query, name, price, currency)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}
func GetProducts(database *sql.DB) ([]Product, error) {
	query := `
	    SELECT * FROM products; 
	`
	rows, err := database.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var products []Product
	for rows.Next() {
		var id int
		var name string
		var price float64
		var currency string

		err := rows.Scan(&id, &name, &price, &currency)
		if err != nil {
			return nil, err
		}
		products = append(products, Product{
			ID:       id,
			Name:     name,
			Price:    price,
			Currency: currency,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}
