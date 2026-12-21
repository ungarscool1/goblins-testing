package main

import (
	"log"
	"net/http"

	"goblins-testing/handler"
)

// newMux routes /health to handler.Health, /greet to handler.Greet and all other paths to handler.Hello, which serves / and returns 404 for the rest.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/greet", handler.Greet)
	mux.HandleFunc("/", handler.Hello)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe(":8080", newMux()))
}
