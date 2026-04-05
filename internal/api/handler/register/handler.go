package register

import (
	"encoding/json"
	"net/http"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	ucRegister "github.com/wurlinney/test-backend-wurlinney/internal/usecase/register"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя с email, паролем и ролью
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body request true "Данные регистрации"
// @Success 201 {object} response
// @Failure 400 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /register [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid request body")
		return
	}

	u, err := h.uc.Execute(r.Context(), ucRegister.Input{
		Email:    req.Email,
		Password: req.Password,
		Role:     user.Role(req.Role),
	})
	if err != nil {
		api.RespondError(w, err)
		return
	}

	api.RespondJSON(w, http.StatusCreated, response{User: dto.UserToDTO(u)})
}
