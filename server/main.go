package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	registerEndpoints()

	log.Fatal(http.ListenAndServe(":1337", nil))
}

func registerEndpoints() {
	http.HandleFunc("GET /lobbies", helloWorld)
	http.HandleFunc("GET /lobbies/new", helloWorld)
	http.HandleFunc("GET /lobbies/join/{id}", helloWorld)
}

func helloWorld(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}
