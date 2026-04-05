package login

import (
	"encoding/json"
	"net/http"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Авторизация по email и паролю
// @Description Проверяет email/пароль и возвращает JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body request true "Учётные данные"
// @Success 200 {object} response
// @Failure 401 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /login [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "email and password are required")
		return
	}

	pair, err := h.uc.Execute(r.Context(), req.Email, req.Password)
	if err != nil {
		api.RespondError(w, err)
		return
	}

	api.RespondJSON(w, http.StatusOK, response{Token: pair.AccessToken, RefreshToken: pair.RefreshToken})
}
