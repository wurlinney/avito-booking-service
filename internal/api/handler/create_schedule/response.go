package create_schedule

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	Schedule dto.ScheduleDTO `json:"schedule"`
}
