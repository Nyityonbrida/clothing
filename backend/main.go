package main

import (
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

func productsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	products:=[]Product{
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
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/products", productsHandler)

	fmt.Println("Clothing server running on http://localhost:8080/products")

	http.ListenAndServe(":8080", nil)
}
