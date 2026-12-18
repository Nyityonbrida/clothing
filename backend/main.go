package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Clothing Store!")
}

func main() {
	http.HandleFunc("/", homeHandler)

	fmt.Println("Clothing server running on http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
