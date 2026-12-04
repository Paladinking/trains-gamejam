package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"trains-server/internal/endpoints"
)

func main() {
	endpoints.RegisterEndpoints()

	slog.Error(fmt.Sprintf("error: %v", http.ListenAndServe(":1337", nil)))
}
