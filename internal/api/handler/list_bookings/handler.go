package list_bookings

import (
	"net/http"
	"strconv"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/api/dto"
)

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

// @Summary Список всех броней (только admin)
// @Description Возвращает все брони с пагинацией. Доступно только роли admin.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Номер страницы" default(1)
// @Param pageSize query int false "Размер страницы" default(20)
// @Success 200 {object} response
// @Failure 401 {object} api.ErrorResponse
// @Failure 403 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /bookings/list [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))

	out, err := h.uc.Execute(r.Context(), page, pageSize)
	if err != nil {
		api.RespondError(w, err)
		return
	}

	api.RespondJSON(w, http.StatusOK, response{
		Bookings: dto.BookingsToDTO(out.Bookings),
		Pagination: pagination{
			Page:     out.Page,
			PageSize: out.PageSize,
			Total:    out.Total,
		},
	})
}
