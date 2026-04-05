package create_booking

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/middleware"
	ucCreateBooking "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_booking"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Создать бронь (только user)
// @Description Бронирует слот от имени текущего пользователя. Доступно только роли user.
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body request true "Данные брони"
// @Success 201 {object} response
// @Failure 400 {object} api.ErrorResponse
// @Failure 401 {object} api.ErrorResponse
// @Failure 403 {object} api.ErrorResponse
// @Failure 404 {object} api.ErrorResponse
// @Failure 409 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /bookings/create [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.RespondErrorMessage(w, http.StatusUnauthorized, api.CodeUnauthorized, "unauthorized")
		return
	}

	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid request body")
		return
	}

	slotID, err := uuid.Parse(req.SlotID)
	if err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid slotId")
		return
	}

	b, err := h.uc.Execute(r.Context(), ucCreateBooking.Input{
		SlotID:               slotID,
		UserID:               userID,
		CreateConferenceLink: req.CreateConferenceLink,
	})
	if err != nil {
		api.RespondErrorNotFound(w, err, api.CodeSlotNotFound)
		return
	}

	api.RespondJSON(w, http.StatusCreated, response{Booking: dto.BookingToDTO(b)})
}
