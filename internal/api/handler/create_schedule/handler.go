package create_schedule

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	ucCreateSchedule "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_schedule"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Создать расписание переговорки (только admin)
// @Description Создает расписание доступности. Доступно только роли admin. Создается один раз, изменению не подлежит. daysOfWeek: 1=Пн, 2=Вт, 3=Ср, 4=Чт, 5=Пт, 6=Сб, 7=Вс. startTime/endTime в формате HH:MM (UTC). Слоты по 30 минут.
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "UUID переговорки" format(uuid)
// @Param body body request true "Расписание: daysOfWeek (1-7), startTime и endTime в формате HH:MM"
// @Success 201 {object} response
// @Failure 400 {object} api.ErrorResponse
// @Failure 401 {object} api.ErrorResponse
// @Failure 403 {object} api.ErrorResponse
// @Failure 404 {object} api.ErrorResponse
// @Failure 409 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid roomId")
		return
	}

	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid request body")
		return
	}

	days := make([]schedule.Weekday, len(req.DaysOfWeek))
	for i, d := range req.DaysOfWeek {
		days[i] = schedule.Weekday(d)
	}

	s, err := h.uc.Execute(r.Context(), ucCreateSchedule.Input{
		RoomID:     roomID,
		DaysOfWeek: days,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	})
	if err != nil {
		api.RespondErrorNotFound(w, err, api.CodeRoomNotFound)
		return
	}

	api.RespondJSON(w, http.StatusCreated, response{Schedule: dto.ScheduleToDTO(s)})
}
