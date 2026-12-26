package main

import (
	"clothing/backend/db"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
)

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Clothing Store!")
}
func createProductHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var product Product
		err := json.NewDecoder(r.Body).Decode(&product)

		if err != nil {
			http.Error(w, "Invalid product data", http.StatusBadRequest)
			return
		}
		if product.Price <= 0 || product.Name == "" {
			http.Error(w, "Product price and name must be valid", http.StatusBadRequest)
			return
		}
		id, err := db.InsertProduct(database, product.Name, product.Price, product.Currency)
		if err != nil {
			http.Error(w, "Could not save product", http.StatusInternalServerError)
			return
		}
		product.ID = int(id)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(product)
	}
}

func productsHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		products, err := db.GetProducts(database)

		if err != nil {
			http.Error(w, "could not retieve products", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)
	}
}

func main() {
	database, err := db.ConnectDB()
	if err != nil {
		fmt.Println("Database connection failed:", err)
		return
	}
	defer database.Close()

	fmt.Println("Database connected successfully!")
	if err := db.CreateProductsTable(database); err != nil {
		fmt.Println("Could not create products table:", err)
		return
	}

	fmt.Println("Products table created successfully!")

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/products", productsHandler(database))
	http.HandleFunc("/products/create", createProductHandler(database))

	fmt.Println("Clothing server running on http://localhost:8080/products")

	http.ListenAndServe(":8080", nil)
}
