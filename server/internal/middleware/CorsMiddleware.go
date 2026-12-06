package middleware

import (
	"net/http"
	"strings"
)

var availableMethods string = ""
var availableHeaders string = ""

type CorsMiddleware struct {
}

func (base *CorsMiddleware) ApplyMilldeware(w http.ResponseWriter, r *http.Request) (http.Handler, error) {
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Allow-Credentials", "false")
	w.Header().Add("Access-Control-Allow-Methods", "*")
	w.Header().Add("Access-Control-Allow-Headers", "*")
	if r.Method == http.MethodOptions {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}), nil
	}
	return nil, nil
}

func boolToString(inp bool) string {
	if inp {
		return "true"
	}
	return "false"
}

func getAllowedMethodsString(methods *[]string) string {
	return combineString(*methods, &availableMethods)
}

func getAllowedHeadersString(headers *[]string) string {
	return combineString(*headers, &availableHeaders)
}

func combineString(inp []string, savedString *string) string {
	if len(inp) != 0 && len(*savedString) != 0 {
		return *savedString
	}
	var sb = strings.Builder{}
	for i, v := range inp {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(strings.ToUpper(v))
	}
	*savedString = sb.String()
	return *savedString
}
