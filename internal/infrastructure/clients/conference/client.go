package conference

import (
	"context"
	"fmt"
	"math/rand/v2"
)

// MockClient имитирует внешний сервис конференций.
type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

// CreateLink генерирует фиктивную ссылку на конференцию.
func (c *MockClient) CreateLink(_ context.Context) (string, error) {
	if rand.IntN(10) == 0 {
		return "", fmt.Errorf("conference service unavailable")
	}
	return fmt.Sprintf("https://meet.example.com/%s", randomID()), nil
}

func randomID() string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 10)
	for i := range b {
		b[i] = letters[rand.IntN(len(letters))]
	}
	return string(b)
}
