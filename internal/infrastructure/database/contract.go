package database

import "context"

//go:generate mockgen -source=contract.go -destination=../../mocks/database/mock.go -package=mock_database

// Logger - интерфейс логгера для repository-слоя.
type Logger interface {
	DebugContext(ctx context.Context, msg string, args ...any)
}
