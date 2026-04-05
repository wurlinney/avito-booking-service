package list_rooms

import (
	"net/http"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Список переговорок (admin и user)
// @Description Возвращает все переговорки. Доступно ролям admin и user.
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response
// @Failure 401 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /rooms/list [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.uc.Execute(r.Context())
	if err != nil {
		api.RespondError(w, err)
		return
	}

	api.RespondJSON(w, http.StatusOK, response{Rooms: dto.RoomsToDTO(rooms)})
}
