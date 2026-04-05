package e2e

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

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
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database"
	bookingRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/booking"
	roomRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/room"
	scheduleRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/schedule"
	slotRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/slot"
	userRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/user"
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

	_ "github.com/jackc/pgx/v5/stdlib"
)

const jwtSecret = "e2e-test-secret"

type e2eEnv struct {
	Server    *httptest.Server
	DB        *sqlx.DB
	container testcontainers.Container
}

func setupE2E(ctx context.Context) (*e2eEnv, error) {
	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("e2e_booking"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres: %w", err)
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("connection string: %w", err)
	}

	db, err := sqlx.Connect("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	if err := database.RunMigrations(connStr, "../../migrations"); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}

	log := slog.Default()
	txManager, ctxGetter := database.NewTxManager(db)

	users := userRepo.New(db, ctxGetter, log)
	rooms := roomRepo.New(db, ctxGetter, log)
	schedules := scheduleRepo.New(db, ctxGetter, log)
	slots := slotRepo.New(db, ctxGetter, log)
	bookings := bookingRepo.New(db, ctxGetter, log)

	router := internalAPI.NewRouter(internalAPI.RouterDeps{
		Log:         log,
		JWTSecret:   jwtSecret,
		MaxBodySize: 10 * 1024 * 1024,

		InfoHandler:           infoHandler.New(),
		DummyLoginHandler:     dummyLoginHandler.New(dummyLoginUC.New(users, jwtSecret)),
		RegisterHandler:       registerHandler.New(registerUC.New(users)),
		LoginHandler:          loginHandler.New(loginUC.New(users, jwtSecret)),
		RefreshHandler:        refreshHandler.New(jwtSecret),
		CreateRoomHandler:     createRoomHandler.New(createRoomUC.New(rooms)),
		ListRoomsHandler:      listRoomsHandler.New(listRoomsUC.New(rooms)),
		CreateScheduleHandler: createScheduleHandler.New(createScheduleUC.New(txManager, rooms, schedules)),
		ListSlotsHandler:      listAvailableSlotsHandler.New(listAvailableSlotsUC.New(rooms, schedules, slots)),
		CreateBookingHandler:  createBookingHandler.New(createBookingUC.New(bookings, nil, log)),
		ListBookingsHandler:   listBookingsHandler.New(listBookingsUC.New(bookings)),
		MyBookingsHandler:     myBookingsHandler.New(myBookingsUC.New(bookings)),
		CancelBookingHandler:  cancelBookingHandler.New(cancelBookingUC.New(txManager, bookings)),
	})

	srv := httptest.NewServer(router)

	return &e2eEnv{
		Server:    srv,
		DB:        db,
		container: pgContainer,
	}, nil
}

func (e *e2eEnv) teardown(ctx context.Context) {
	e.Server.Close()
	if e.DB != nil {
		_ = e.DB.Close()
	}
	if e.container != nil {
		_ = e.container.Terminate(ctx)
	}
}
