package conference

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"
)

type mockConferenceService struct {
	FailureRate float64       // вероятность возврата ошибки
	Delay       time.Duration // задержка ответа от сервиса
}

func NewMockConferenceService(failureRate float64, delay time.Duration) *mockConferenceService {
	return &mockConferenceService{
		FailureRate: failureRate,
		Delay:       delay,
	}
}

func (m *mockConferenceService) CreateLink(ctx context.Context, bookingId string) (string, error) {
	// имитация (не)доступности сервиса
	if rand.Float64() < m.FailureRate {
		return "", fmt.Errorf("conference service unavaliable")
	}
	select {
	case <-ctx.Done():
		return "", fmt.Errorf("conference service operation cancelled or timeout: %w", ctx.Err())
	case <-time.After(m.Delay):
	}

	// имитация ошибки после ожидания
	if rand.Float64() < m.FailureRate {
		return "", fmt.Errorf("conference service some error")
	}

	return fmt.Sprintf("https://mock.conference/%s", bookingId), nil

}
