package main

import (
	"fmt"
	"log/slog"
	"net/http"
)

func main() {
	registerEndpoints()

	slog.Error(fmt.Sprintf("error: %v", http.ListenAndServe(":1337", nil)))
}

func registerEndpoints() {
	http.HandleFunc("GET /lobbies", helloWorld)
	http.HandleFunc("GET /lobbies/new", helloWorld)
	http.HandleFunc("GET /lobbies/join/{id}", helloWorld)
}

func helloWorld(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}
