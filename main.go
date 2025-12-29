package main

import (
	"log"
	"net/http"
)

func main() {
	// Serve everything inside ./src at the root URL
	fs := http.FileServer(http.Dir("./src"))
	http.Handle("/", fs)

	log.Println("Server running at http://localhost:8080")

	// Plain HTTP (no TLS)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
