package middleware

import "net/http"

// writeJSON отправляет JSON-ответ с правильным Content-Type.
func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(body)) //nolint:errcheck
}
