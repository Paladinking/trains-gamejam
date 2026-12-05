package endpoints

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"trains-server/internal/lobby"

	"github.com/coder/websocket"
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
	fmt.Fprintf(w, "\"ws_url\": \"ws://%s/lobbies/join/%s\"", currentDomain, lobby.Id.String())
}

func joinLobby(w http.ResponseWriter, r *http.Request) {
	lobbyId := r.PathValue("id")

	if lobby.GetLobby(lobbyId) == nil {
		http.Error(w, "Lobby not found", http.StatusNotFound)
		return
	} else {
		joinLobbyWebsocket(w, r)
	}
}

func joinLobbyWebsocket(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade to websocket", http.StatusInternalServerError)
		return
	}

	defer conn.CloseNow()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	conn.Close(websocket.StatusNormalClosure, "")
}
