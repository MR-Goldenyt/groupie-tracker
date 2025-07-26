package main

import (
	"fmt"
	"log"
	"net/http"

	backend "groupie-tracker/project/backEnd"
)

func main() {
	addr := ":8080"

	// Serve static assets from template and static under /static/
	http.Handle("/static/", backend.AssetHandler())

	// Print and start server
	fmt.Printf("🚀 Server listening at http://localhost%s\n", addr)
	log.Printf("Starting server on %s", addr[1:])

	// Dynamic routes
	http.HandleFunc("/", backend.Handler)

	// Run server
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
