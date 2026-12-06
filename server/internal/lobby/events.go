package lobby

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"

	"github.com/Paladinking/trains-gamejam/common/models"
)

// The comands that can come from teh
var known_events = []string {
	"placement_request",
}

type EventConsumer interface {
	HandlePlaceRequest(sender string, req *models.PlaceEvent)
}

type event_descriptor struct {
	EventType string `json:"event_type"`
}

func get_event_type(data []byte) (string, error) {
	var descriptor = struct {
		EventType string `json:"event_type"`
	}{}

	if err := json.Unmarshal(data, &descriptor); err != nil {
		return "", err
	}

	if !slices.Contains(known_events, descriptor.EventType) {
		return "", fmt.Errorf("Unknown event type %s", descriptor.EventType)
	}

	return descriptor.EventType, nil
}

func handle_connection(username string, value []byte, consumer EventConsumer) {
	var ev_type, err = get_event_type(value)
	if err != nil {
		slog.Warn("Failed to parse the connection description", slog.String("error", err.Error()))
		return
	}

	slog.Info("New message", slog.String("body", string(value)))
	switch ev_type {
		case "placement_request": {
			var parsed = models.PlaceEvent{}
			if err := json.Unmarshal(value, &parsed); err != nil {
				slog.Error("Faield to parse the place request",
					slog.String("error", err.Error()))
				return
			}

			consumer.HandlePlaceRequest(username, &parsed)
		}
	}
}
