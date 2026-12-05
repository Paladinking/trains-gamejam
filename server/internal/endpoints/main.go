package endpoints

import (
	"encoding/json"
	"fmt"
	"net/http"
	"trains-server/internal/lobby"
)

const currentDomain = "localhost:1337"

func RegisterEndpoints() {
	http.HandleFunc("GET /lobbies", getLobbies)
	http.HandleFunc("GET /lobbies/new", createLobby)
	http.HandleFunc("GET /lobbies/join/{id}", joinLobby)
}

func getLobbies(w http.ResponseWriter, r *http.Request) {
	lobbies, err := json.Marshal(lobby.GetLobbyViews())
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

func joinLobby(w http.ResponseWriter, r *http.Request) {
	lobbyId := r.URL.Query().Get("id")

	if lobby.GetLobby(lobbyId) == nil {
		http.Error(w, "Lobby not found", http.StatusNotFound)
		return
	} else {
		fmt.Fprintf(w, "\"ws_url\": \"ws://%s/lobbies/join/%s\"", currentDomain, lobbyId)
	}
}
