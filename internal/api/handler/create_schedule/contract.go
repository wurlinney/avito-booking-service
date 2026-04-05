package create_schedule

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	ucCreateSchedule "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_schedule"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/create_schedule/mock.go -package=mock_handler_create_schedule

type UseCase interface {
	Execute(ctx context.Context, in ucCreateSchedule.Input) (schedule.Schedule, error)
}
