package create_room

import (
	"encoding/json"
	"net/http"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
	ucCreateRoom "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_room"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Создать переговорку (только admin)
// @Description Создает новую переговорку. Доступно только роли admin.
// @Tags Rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body request true "Данные переговорки"
// @Success 201 {object} response
// @Failure 400 {object} api.ErrorResponse
// @Failure 401 {object} api.ErrorResponse
// @Failure 403 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /rooms/create [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "name is required")
		return
	}

	room, err := h.uc.Execute(r.Context(), ucCreateRoom.Input{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
	})
	if err != nil {
		api.RespondError(w, err)
		return
	}

	api.RespondJSON(w, http.StatusCreated, response{Room: dto.RoomToDTO(room)})
}
