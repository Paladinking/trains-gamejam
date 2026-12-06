package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"trains-server/internal/endpoints"
	"trains-server/internal/middleware"
	"trains-server/internal/state"
)

func main() {
	var conf, err = state.ReadSettings("settings.json")
	if err != nil {
		panic(fmt.Sprintf("Failed to read settings: %v", err.Error()))
	}
	state.Current = conf

	middleware.Default.AddMiddleware(&middleware.CorsMiddleware{ })
	endpoints.RegisterEndpoints()

	slog.Error(fmt.Sprintf("error: %v", http.ListenAndServe(":1337", nil)))
}
