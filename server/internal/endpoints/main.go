package endpoints

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"trains-server/internal/lobby"

	"github.com/coder/websocket"
)

const currentDomain = "localhost:1337"

type LobbyConnection struct {
	Websocket_url string `json:"ws_url"`
}

func getLobbyConnection(lobbyId string) *LobbyConnection {
	return &LobbyConnection{
		Websocket_url: fmt.Sprintf("ws://%s/lobbies/join/%s", currentDomain, lobbyId),
	}
}

func RegisterEndpoints() {
	http.HandleFunc("GET /lobbies", getLobbies)
	http.HandleFunc("GET /lobbies/new", createLobby)
	http.HandleFunc("GET /lobbies/connect/{id}", getLobbyConnString)
	http.HandleFunc("GET /lobbies/join/{id}", joinLobby)
}

func getLobbies(w http.ResponseWriter, r *http.Request) {
	lobbies, err := json.Marshal(lobby.GetLobbyViews())
	if err != nil {
		http.Error(w, "Failed to marshal lobbies", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, string(lobbies))
}

func createLobby(w http.ResponseWriter, r *http.Request) {
	lobby := lobby.CreateNamedLobby()
	json, err := json.Marshal(getLobbyConnection(lobby.Id.String()))
	if err != nil {
		http.Error(w, "Failed to marshal lobby connection", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, string(json))
}

func getLobbyConnString(w http.ResponseWriter, r *http.Request) {
	lobbyId := r.PathValue("id")
	var connInfo = getLobbyConnection(lobbyId)
	if connInfo == nil {
		http.Error(w, "Lobby not found", http.StatusNotFound)
		return
	}

	json, err := json.Marshal(connInfo)
	if err != nil {
		http.Error(w, "Failed to marshal lobby connection", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, string(json))
}

func joinLobby(w http.ResponseWriter, r *http.Request) {
	lobbyId := r.PathValue("id")

	var lobby = lobby.GetLobby(lobbyId)
	if lobby == nil {
		http.Error(w, "Lobby not found", http.StatusNotFound)
		return
	} else {
		joinLobbyWebsocket(w, r, lobby)
	}
}

func joinLobbyWebsocket(w http.ResponseWriter, r *http.Request, lobby *lobby.Lobby) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade to websocket", http.StatusInternalServerError)
		return
	}

	lobby.AddPlayer(conn)
	slog.Info("New WS connection")
}
