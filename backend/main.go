package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Clothing Store!")
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `[
	{
	"id":1,
	"name": "Classic T-Shirt",
	"price": 8500,
	"currency": "NGN"
	}]`)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/products", productsHandler)

	fmt.Println("Clothing server running on http://localhost:8080/products")

	http.ListenAndServe(":8080", nil)
}
