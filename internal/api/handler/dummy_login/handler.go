package dummy_login

import (
	"encoding/json"
	"net/http"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Получить тестовый JWT по роли
// @Description Выдаёт тестовый JWT для роли admin или user с фиксированным UUID
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body request true "Роль (admin/user)"
// @Success 200 {object} response
// @Failure 400 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /dummyLogin [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid request body")
		return
	}

	role := user.Role(req.Role)
	if !role.IsValid() {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "role must be admin or user")
		return
	}

	pair, err := h.uc.Execute(r.Context(), role)
	if err != nil {
		api.RespondError(w, err)
		return
	}

	api.RespondJSON(w, http.StatusOK, response{Token: pair.AccessToken, RefreshToken: pair.RefreshToken})
}
