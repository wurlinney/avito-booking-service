package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
)

// ErrorCode - коды ошибок API.
type ErrorCode string

const (
	CodeInvalidRequest    ErrorCode = "INVALID_REQUEST"
	CodeUnauthorized      ErrorCode = "UNAUTHORIZED"
	CodeForbidden         ErrorCode = "FORBIDDEN"
	CodeNotFound          ErrorCode = "NOT_FOUND"
	CodeRoomNotFound      ErrorCode = "ROOM_NOT_FOUND"
	CodeSlotNotFound      ErrorCode = "SLOT_NOT_FOUND"
	CodeBookingNotFound   ErrorCode = "BOOKING_NOT_FOUND"
	CodeSlotAlreadyBooked ErrorCode = "SLOT_ALREADY_BOOKED"
	CodeScheduleExists    ErrorCode = "SCHEDULE_EXISTS"
	CodeInternalError     ErrorCode = "INTERNAL_ERROR"
)

// ErrorResponse - формат ошибки API.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody - тело ошибки.
type ErrorBody struct {
	Code    ErrorCode `json:"code" example:"INVALID_REQUEST"`
	Message string    `json:"message" example:"invalid request"`
}

// RespondErrorMessage отправляет ошибку с указанным кодом и сообщением.
func RespondErrorMessage(w http.ResponseWriter, status int, code ErrorCode, message string) {
	RespondJSON(w, status, ErrorResponse{
		Error: ErrorBody{Code: code, Message: message},
	})
}

// RespondErrorNotFound маппит доменную ошибку, подставляя специфичный not-found код.
func RespondErrorNotFound(w http.ResponseWriter, err error, notFoundCode ErrorCode) {
	if errors.Is(err, domain.ErrNotFound) {
		RespondErrorMessage(w, http.StatusNotFound, notFoundCode, domain.ErrNotFound.Error())
		return
	}
	RespondError(w, err)
}

// RespondJSON отправляет JSON-ответ с указанным статусом.
func RespondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

// RespondError маппит доменную ошибку в HTTP-ответ с правильным кодом и сообщением.
func RespondError(w http.ResponseWriter, err error) {
	code, status, msg := mapError(err)
	if status == http.StatusInternalServerError {
		slog.Error("internal error", "error", err)
	}
	RespondJSON(w, status, ErrorResponse{
		Error: ErrorBody{Code: code, Message: msg},
	})
}

// userMessage извлекает понятное сообщение из цепочки ошибок.
// "register: password must be at least 8 characters: invalid request" -> "password must be at least 8 characters"
func userMessage(err, sentinel error) string {
	full := err.Error()
	suffix := ": " + sentinel.Error()
	trimmed := strings.TrimSuffix(full, suffix)
	if trimmed == full {
		return sentinel.Error()
	}
	if idx := strings.Index(trimmed, ": "); idx != -1 {
		return trimmed[idx+2:]
	}
	return sentinel.Error()
}

// mapError определяет HTTP-статус, код и безопасное сообщение по доменной ошибке.
func mapError(err error) (ErrorCode, int, string) {
	switch {
	case errors.Is(err, domain.ErrInvalidRequest):
		return CodeInvalidRequest, http.StatusBadRequest, userMessage(err, domain.ErrInvalidRequest)
	case errors.Is(err, domain.ErrSlotInPast):
		return CodeInvalidRequest, http.StatusBadRequest, domain.ErrSlotInPast.Error()
	case errors.Is(err, domain.ErrEmailTaken):
		return CodeInvalidRequest, http.StatusBadRequest, domain.ErrEmailTaken.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		return CodeUnauthorized, http.StatusUnauthorized, domain.ErrUnauthorized.Error()
	case errors.Is(err, domain.ErrForbidden):
		return CodeForbidden, http.StatusForbidden, domain.ErrForbidden.Error()
	case errors.Is(err, domain.ErrNotFound):
		return CodeNotFound, http.StatusNotFound, domain.ErrNotFound.Error()
	case errors.Is(err, domain.ErrSlotAlreadyBooked):
		return CodeSlotAlreadyBooked, http.StatusConflict, domain.ErrSlotAlreadyBooked.Error()
	case errors.Is(err, domain.ErrScheduleExists):
		return CodeScheduleExists, http.StatusConflict, domain.ErrScheduleExists.Error()
	default:
		return CodeInternalError, http.StatusInternalServerError, "internal server error"
	}
}
