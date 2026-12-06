package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"trains-server/internal/endpoints"
	"trains-server/internal/middleware"
)

func main() {
	middleware.Default.AddMiddleware(&middleware.CorsMiddleware{ })
	endpoints.RegisterEndpoints()

	slog.Error(fmt.Sprintf("error: %v", http.ListenAndServe(":1337", nil)))
}
