package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	internalAPI "github.com/wurlinney/test-backend-wurlinney/internal/api"
	cancelBookingHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/cancel_booking"
	createBookingHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/create_booking"
	createRoomHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/create_room"
	createScheduleHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/create_schedule"
	dummyLoginHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/dummy_login"
	infoHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/info"
	listAvailableSlotsHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/list_available_slots"
	listBookingsHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/list_bookings"
	listRoomsHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/list_rooms"
	loginHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/login"
	myBookingsHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/my_bookings"
	refreshHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/refresh"
	registerHandler "github.com/wurlinney/test-backend-wurlinney/internal/api/handler/register"
	"github.com/wurlinney/test-backend-wurlinney/internal/config"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/clients/conference"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database"
	bookingRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/booking"
	roomRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/room"
	scheduleRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/schedule"
	slotRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/slot"
	userRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/user"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/logger"
	cancelBookingUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/cancel_booking"
	createBookingUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_booking"
	createRoomUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_room"
	createScheduleUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_schedule"
	dummyLoginUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/dummy_login"
	listAvailableSlotsUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_available_slots"
	listBookingsUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_bookings"
	listRoomsUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_rooms"
	loginUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/login"
	myBookingsUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/my_bookings"
	registerUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/register"

	_ "github.com/wurlinney/test-backend-wurlinney/docs"
)

// @title Room Booking Service
// @version 1.0
// @description Сервис бронирования переговорок
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your token as: Bearer {token}
func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	log := logger.Setup(cfg.Logger)
	slog.SetDefault(log)

	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		panic(fmt.Sprintf("failed to connect to database: %v", err))
	}
	defer func() { _ = db.Close() }()

	if err := database.RunMigrations(database.DSN(cfg.Database), cfg.Database.MigrationsPath); err != nil {
		panic(fmt.Sprintf("failed to run migrations: %v", err))
	}
	log.Info("migrations applied")

	txManager, ctxGetter := database.NewTxManager(db)

	userRepository := userRepo.New(db, ctxGetter, log)
	roomRepository := roomRepo.New(db, ctxGetter, log)
	scheduleRepository := scheduleRepo.New(db, ctxGetter, log)
	slotRepository := slotRepo.New(db, ctxGetter, log)
	bookingRepository := bookingRepo.New(db, ctxGetter, log)

	confService := conference.NewMockClient()

	router := internalAPI.NewRouter(internalAPI.RouterDeps{
		Log:         log,
		JWTSecret:   cfg.JWT.Secret,
		MaxBodySize: cfg.Server.MaxBodySize,

		InfoHandler:           infoHandler.New(),
		DummyLoginHandler:     dummyLoginHandler.New(dummyLoginUC.New(userRepository, cfg.JWT.Secret)),
		RegisterHandler:       registerHandler.New(registerUC.New(userRepository)),
		LoginHandler:          loginHandler.New(loginUC.New(userRepository, cfg.JWT.Secret)),
		RefreshHandler:        refreshHandler.New(cfg.JWT.Secret),
		CreateRoomHandler:     createRoomHandler.New(createRoomUC.New(roomRepository)),
		ListRoomsHandler:      listRoomsHandler.New(listRoomsUC.New(roomRepository)),
		CreateScheduleHandler: createScheduleHandler.New(createScheduleUC.New(txManager, roomRepository, scheduleRepository)),
		ListSlotsHandler:      listAvailableSlotsHandler.New(listAvailableSlotsUC.New(roomRepository, scheduleRepository, slotRepository)),
		CreateBookingHandler:  createBookingHandler.New(createBookingUC.New(bookingRepository, confService, log)),
		ListBookingsHandler:   listBookingsHandler.New(listBookingsUC.New(bookingRepository)),
		MyBookingsHandler:     myBookingsHandler.New(myBookingsUC.New(bookingRepository)),
		CancelBookingHandler:  cancelBookingHandler.New(cancelBookingUC.New(txManager, bookingRepository)),
	})

	srv := internalAPI.NewServer(cfg.Server, router)

	go func() {
		log.Info("starting server", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	internalAPI.GracefulShutdown(ctx, srv, log)
}
