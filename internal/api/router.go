package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/middleware"
)

// RouterDeps - зависимости для создания роутера.
type RouterDeps struct {
	Log         *slog.Logger
	JWTSecret   string
	MaxBodySize int

	InfoHandler           http.Handler
	DummyLoginHandler     http.Handler
	RegisterHandler       http.Handler
	LoginHandler          http.Handler
	RefreshHandler        http.Handler
	CreateRoomHandler     http.Handler
	ListRoomsHandler      http.Handler
	CreateScheduleHandler http.Handler
	ListSlotsHandler      http.Handler
	CreateBookingHandler  http.Handler
	ListBookingsHandler   http.Handler
	MyBookingsHandler     http.Handler
	CancelBookingHandler  http.Handler
}

// NewRouter создает chi.Router со всеми маршрутами и middleware.
func NewRouter(d RouterDeps) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recovery(d.Log))
	r.Use(middleware.Logger(d.Log))
	r.Use(middleware.BodyLimit(int64(d.MaxBodySize)))

	r.Get("/", d.InfoHandler.ServeHTTP)
	r.Get("/_info", d.InfoHandler.ServeHTTP)
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Post("/dummyLogin", d.DummyLoginHandler.ServeHTTP)
	r.Post("/register", d.RegisterHandler.ServeHTTP)
	r.Post("/login", d.LoginHandler.ServeHTTP)
	r.Post("/refresh", d.RefreshHandler.ServeHTTP)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(d.JWTSecret))

		r.Get("/rooms/list", d.ListRoomsHandler.ServeHTTP)

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(user.RoleAdmin))
			r.Post("/rooms/create", d.CreateRoomHandler.ServeHTTP)
			r.Post("/rooms/{roomId}/schedule/create", d.CreateScheduleHandler.ServeHTTP)
		})

		r.Get("/rooms/{roomId}/slots/list", d.ListSlotsHandler.ServeHTTP)

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(user.RoleAdmin))
			r.Get("/bookings/list", d.ListBookingsHandler.ServeHTTP)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(user.RoleUser))
			r.Post("/bookings/create", d.CreateBookingHandler.ServeHTTP)
			r.Get("/bookings/my", d.MyBookingsHandler.ServeHTTP)
			r.Post("/bookings/{bookingId}/cancel", d.CancelBookingHandler.ServeHTTP)
		})
	})

	return r
}
