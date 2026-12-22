package main

import (
	"clothing/backend/db"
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
func createProductHandler(w http.ResponseWriter, r *http.Request) {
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
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)

}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	products := []Product{
		{
			ID:       1,
			Name:     "Classic T-Shirt",
			Price:    8500,
			Currency: "NGN",
		},
		{
			ID:       2,
			Name:     "Polo",
			Price:    8000,
			Currency: "NGN",
		},
	}
	json.NewEncoder(w).Encode(products)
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

	err = db.InsertProduct(database, "Denim Jacket", 18000, "NGN")
	if err != nil {
		fmt.Println("Could not insert product:", err)
		return
	}
	fmt.Println("Product inserted successfully!")

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/products", productsHandler)
	http.HandleFunc("/products/create", createProductHandler)

	fmt.Println("Clothing server running on http://localhost:8080/products")

	http.ListenAndServe(":8080", nil)
}
