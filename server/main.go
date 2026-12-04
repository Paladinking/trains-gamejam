package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"trains-server/internal/lobby"
)

func main() {
	registerEndpoints()

	slog.Error(fmt.Sprintf("error: %v", http.ListenAndServe(":1337", nil)))
}

func registerEndpoints() {
	http.HandleFunc("GET /lobbies", getLobbies)
	http.HandleFunc("GET /lobbies/new", createLobby)
	http.HandleFunc("GET /lobbies/join/{id}", helloWorld)
}

func getLobbies(w http.ResponseWriter, r *http.Request) {
	lobbies, err := json.Marshal(lobby.GetLobbies())
	if err != nil {
		http.Error(w, "Failed to marshal lobbies", http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "%s", lobbies)
}

func createLobby(w http.ResponseWriter, r *http.Request) {
	lobby := lobby.CreateNamedLobby()
	fmt.Fprintf(w, "\"ws_url\": \"%s\"", lobby.Id.String())
}

func helloWorld(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}
