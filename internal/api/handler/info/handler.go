package info

import "net/http"

type Handler struct{}

func New() *Handler {
	return &Handler{}
}

// @Summary Health check
// @Description Возвращает 200 на любой запрос
// @Tags Info
// @Success 200
// @Router /_info [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
