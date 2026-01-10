package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/turtlepavlo/event-service/internal/domain"
)

func TestEventService_CreateEvent(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		actor     domain.Performer
		event     *domain.Event
		mockSetup func(m *MockEventRepo)
		wantErr   bool
	}{
		{
			name:  "success basic",
			actor: domain.Performer{ID: 1, Role: "performer"},
			event: &domain.Event{Name: "Rock Fest", DateStart: now.Add(24 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(100), nil)
			},
			wantErr: false,
		},
		{
			name:      "non performer forbidden",
			actor:     domain.Performer{ID: 2, Role: "user"},
			event:     &domain.Event{Name: "Jazz Night", DateStart: now.Add(24 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {},
			wantErr:   true,
		},
		{
			name:      "past date",
			actor:     domain.Performer{ID: 3, Role: "performer"},
			event:     &domain.Event{Name: "Retro Party", DateStart: now.Add(-48 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {},
			wantErr:   true,
		},
		{
			name:  "repository failure",
			actor: domain.Performer{ID: 4, Role: "performer"},
			event: &domain.Event{Name: "Indie Show", DateStart: now.Add(4 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(0), errors.New("db failure"))
			},
			wantErr: true,
		},
		{
			name:  "event name empty",
			actor: domain.Performer{ID: 5, Role: "performer"},
			event: &domain.Event{Name: "", DateStart: now.Add(2 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(1), nil)
			},
			wantErr: false,
		},
		{
			name:  "extremely long name",
			actor: domain.Performer{ID: 6, Role: "performer"},
			event: &domain.Event{
				Name:      string(make([]rune, 3000)),
				DateStart: now.Add(48 * time.Hour),
			},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(10), nil)
			},
			wantErr: false,
		},
		{
			name:  "exactly now +1s date",
			actor: domain.Performer{ID: 7, Role: "performer"},
			event: &domain.Event{Name: "EdgeCase Soon", DateStart: now.Add(time.Second)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(12), nil)
			},
			wantErr: false,
		},
		{
			name:  "zero performer ID",
			actor: domain.Performer{ID: 0, Role: "performer"},
			event: &domain.Event{Name: "Zero ID Test", DateStart: now.Add(24 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(55), nil)
			},
			wantErr: false,
		},
		{
			name:  "multiple repository calls simulated",
			actor: domain.Performer{ID: 8, Role: "performer"},
			event: &domain.Event{Name: "Heavy Load", DateStart: now.Add(5 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.Anything).Return(int64(1), nil).Times(1)
			},
			wantErr: false,
		},
		{
			name:      "unauthorized role admin",
			actor:     domain.Performer{ID: 9, Role: "admin"},
			event:     &domain.Event{Name: "Management Summit", DateStart: now.Add(7 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {},
			wantErr:   true,
		},
		{
			name:      "unauthorized empty role",
			actor:     domain.Performer{ID: 9, Role: ""},
			event:     &domain.Event{Name: "Unknown Role", DateStart: now.Add(7 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {},
			wantErr:   true,
		},
		{
			name:      "date exactly now (invalid)",
			actor:     domain.Performer{ID: 10, Role: "performer"},
			event:     &domain.Event{Name: "Boundary Time", DateStart: now},
			mockSetup: func(m *MockEventRepo) {},
			wantErr:   true,
		},
		{
			name:  "event with far future date (valid)",
			actor: domain.Performer{ID: 11, Role: "performer"},
			event: &domain.Event{Name: "Mars Colony Party", DateStart: now.Add(365 * 24 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(99), nil)
			},
			wantErr: false,
		},
		{
			name:  "repository returns negative ID",
			actor: domain.Performer{ID: 12, Role: "performer"},
			event: &domain.Event{Name: "Negative ID Event", DateStart: now.Add(12 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(int64(-1), nil)
			},
			wantErr: false,
		},
		{
			name:  "repository panic simulated",
			actor: domain.Performer{ID: 13, Role: "performer"},
			event: &domain.Event{Name: "Panic Sim", DateStart: now.Add(1 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Run(func(args mock.Arguments) {
					panic("unexpected panic")
				}).Return(int64(0), nil)
			},
			wantErr: true,
		},
		{
			name:  "actor role uppercase PERFORMER",
			actor: domain.Performer{ID: 14, Role: "PERFORMER"},
			event: &domain.Event{Name: "Case Sensitivity", DateStart: now.Add(3 * time.Hour)},
			mockSetup: func(m *MockEventRepo) {
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockEventRepo)
			tc.mockSetup(repo)
			srv := NewEventService(repo, zap.NewNop())

			defer func() {
				if r := recover(); r != nil {
					assert.True(t, tc.wantErr, "panic should only occur for expected error cases")
				}
			}()

			_, err := srv.CreateEvent(context.Background(), tc.actor, tc.event)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			repo.AssertExpectations(t)
		})
	}
}
