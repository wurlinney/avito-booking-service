package refresh

import (
	"encoding/json"
	"net/http"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

// Handler - обработчик POST /refresh.
type Handler struct {
	jwtSecret string
}

// New создает Handler для обновления токенов.
func New(jwtSecret string) *Handler {
	return &Handler{jwtSecret: jwtSecret}
}

// @Summary Обновить access-токен по refresh-токену
// @Description Принимает refresh-токен и возвращает новую пару access + refresh токенов. Не требует авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body request true "Refresh-токен"
// @Success 200 {object} response
// @Failure 400 {object} api.ErrorResponse
// @Failure 401 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /refresh [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid request body")
		return
	}

	if req.RefreshToken == "" {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "refreshToken is required")
		return
	}

	claims, err := auth.ParseRefreshToken(req.RefreshToken, h.jwtSecret)
	if err != nil {
		api.RespondErrorMessage(w, http.StatusUnauthorized, api.CodeUnauthorized, "invalid or expired refresh token")
		return
	}

	pair, err := auth.GenerateTokenPair(claims.UserID, claims.Role, h.jwtSecret)
	if err != nil {
		api.RespondErrorMessage(w, http.StatusInternalServerError, api.CodeInternalError, "internal server error")
		return
	}

	api.RespondJSON(w, http.StatusOK, response{Token: pair.AccessToken, RefreshToken: pair.RefreshToken})
}
