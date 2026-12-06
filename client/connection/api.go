package connection

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Paladinking/trains-gamejam/common/models"
)

func GetLobbiesList(BackendURL string) ([]*models.LobbyView, error) {
	var res, err = http.Get(fmt.Sprintf("%s/lobbies", BackendURL))
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to get lobbies list. Status code: %d", res.StatusCode)
	}

	var body, respErr = io.ReadAll(res.Body)
	if respErr != nil { return nil, respErr }

	var parsed = []*models.LobbyView{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	return parsed, nil
}

func GetNewLobby(BackendURL string) (*models.LobbyConnectionInfo, error) {
	var res, err = http.Get(fmt.Sprintf("%s/lobbies/new", BackendURL))
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to create a new lobby. Status code: %d", res.StatusCode)
	}

	var body, respErr = io.ReadAll(res.Body)
	if respErr != nil { return nil, respErr }

	var parsed = &models.LobbyConnectionInfo{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	return parsed, nil
}

func GetLobbyConn(BackendURL string, lobby *models.LobbyView) (*models.LobbyConnectionInfo, error) {
	var res, err = http.Get(fmt.Sprintf("%s/lobbies/connect/%s", BackendURL, lobby.Id))
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to connnect to a lobby. Status code: %d", res.StatusCode)
	}

	var body, respErr = io.ReadAll(res.Body)
	if respErr != nil { return nil, respErr }

	var parsed = &models.LobbyConnectionInfo{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	return parsed, nil
}
