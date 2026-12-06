package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
)

type Middleware interface {
	// returns new handler if the result of the middleware should affect the end API result
	// and error if the one occurs
	ApplyMilldeware(w http.ResponseWriter, r *http.Request) (http.Handler, error)
}

type MiddlewareChain struct {
	Chain []Middleware
}

var Default = MiddlewareChain{}

// Passes the request regardldess to method
func (base *MiddlewareChain) Apply(handler http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, v := range base.Chain {
			if v == nil {
				continue
			}
			var newHandler, err = v.ApplyMilldeware(w, r)
			if err != nil {
				slog.Error(fmt.Sprintf("Failed to execute middleware chain: %s", err.Error()))
				return
			}
			if newHandler != nil {
				newHandler.ServeHTTP(w, r)
				return
			}
		}
		handler.ServeHTTP(w, r)
	})
}
func (base *MiddlewareChain) AddMiddleware(new Middleware) {
	base.Chain = append(base.Chain, new)
}
