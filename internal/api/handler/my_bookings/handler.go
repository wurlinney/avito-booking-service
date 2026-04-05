package my_bookings

import (
	"net/http"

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

// @Summary Мои брони (только user)
// @Description Возвращает активные будущие брони текущего пользователя. Доступно только роли user.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response
// @Failure 401 {object} api.ErrorResponse
// @Failure 403 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /bookings/my [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		api.RespondErrorMessage(w, http.StatusUnauthorized, api.CodeUnauthorized, "unauthorized")
		return
	}

	bookings, err := h.uc.Execute(r.Context(), userID)
	if err != nil {
		api.RespondError(w, err)
		return
	}

	api.RespondJSON(w, http.StatusOK, response{Bookings: dto.BookingsToDTO(bookings)})
}
