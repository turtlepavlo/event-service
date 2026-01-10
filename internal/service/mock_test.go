package service

import (
	"context"

	"github.com/stretchr/testify/mock"
	"github.com/turtlepavlo/event-service/internal/storage"
)

type MockEventRepo struct {
	mock.Mock
}

func (m *MockEventRepo) CreateEvent(ctx context.Context, e storage.Events) (int64, error) {
	args := m.Called(ctx, e)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockEventRepo) UpdateEvent(ctx context.Context, e storage.Events) error {
	args := m.Called(ctx, e)
	return args.Error(0)
}
func (m *MockEventRepo) CreateTickets(ctx context.Context, t []storage.Tickets) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}
func (m *MockEventRepo) GetEventPerformerID(ctx context.Context, id int64) (int64, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockEventRepo) GetVenueID(ctx context.Context, id int64) (int64, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(int64), args.Error(1)
}
