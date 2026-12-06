package endpoints

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"trains-server/internal/lobby"
	"trains-server/internal/middleware"
	"trains-server/internal/state"

	"github.com/coder/websocket"
)

type LobbyConnection struct {
	Websocket_url string `json:"ws_url"`
}

func getLobbyConnection(lobbyId string) *LobbyConnection {
	return &LobbyConnection{
		Websocket_url: fmt.Sprintf("ws://%s/lobbies/join/%s", state.Current.ServerConfig.Address, lobbyId),
	}
}

func RegisterEndpoints() {
	http.Handle("GET /lobbies", middleware.Default.Apply(getLobbies))
	http.Handle("GET /lobbies/new", middleware.Default.Apply(createLobby))
	http.Handle("GET /lobbies/connect/{id}", middleware.Default.Apply(getLobbyConnString))
	http.Handle("GET /lobbies/join/{id}", middleware.Default.Apply(joinLobby))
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
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"*"},
	})
	if err != nil {
		http.Error(w, "Failed to upgrade to websocket", http.StatusInternalServerError)
		return
	}

	lobby.AddPlayer(conn)
	slog.Info("New WS connection")
}
