package list_available_slots

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Доступные слоты по переговорке и дате (admin и user)
// @Description Возвращает свободные 30-минутные слоты. Доступно ролям admin и user.
// @Tags Slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "UUID переговорки" format(uuid)
// @Param date query string true "Дата в формате YYYY-MM-DD, например 2026-04-07" format(date)
// @Success 200 {object} response
// @Failure 400 {object} api.ErrorResponse
// @Failure 401 {object} api.ErrorResponse
// @Failure 404 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid roomId")
		return
	}

	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "date parameter is required")
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid date format, expected YYYY-MM-DD")
		return
	}

	slots, err := h.uc.Execute(r.Context(), roomID, date)
	if err != nil {
		api.RespondErrorNotFound(w, err, api.CodeRoomNotFound)
		return
	}

	api.RespondJSON(w, http.StatusOK, response{Slots: dto.SlotsToDTO(slots)})
}
