package cancel_booking

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/middleware"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Отменить бронь (только user)
// @Description Отменяет бронь текущего пользователя. Операция идемпотентна - повторный вызов не является ошибкой. Доступно только роли user.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "UUID брони"
// @Success 200 {object} response
// @Failure 401 {object} api.ErrorResponse
// @Failure 403 {object} api.ErrorResponse
// @Failure 404 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.RespondErrorMessage(w, http.StatusUnauthorized, api.CodeUnauthorized, "unauthorized")
		return
	}

	bookingID, err := uuid.Parse(chi.URLParam(r, "bookingId"))
	if err != nil {
		api.RespondErrorMessage(w, http.StatusBadRequest, api.CodeInvalidRequest, "invalid bookingId")
		return
	}

	b, err := h.uc.Execute(r.Context(), bookingID, userID)
	if err != nil {
		api.RespondErrorNotFound(w, err, api.CodeBookingNotFound)
		return
	}

	api.RespondJSON(w, http.StatusOK, response{Booking: dto.BookingToDTO(b)})
}
