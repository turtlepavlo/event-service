package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/turtlepavlo/event-service/internal/domain"
)

func TestEventService_UpdateEvent(t *testing.T) {
	type tc struct {
		name      string
		actor     domain.Performer
		event     *domain.Event
		mockSetup func(m *MockEventRepo)
		assertion func(t *testing.T, m *MockEventRepo)
		wantErr   bool
	}

	tests := []tc{
		{
			name:  "success update basic",
			actor: domain.Performer{ID: 10, Role: "performer"},
			event: &domain.Event{ID: 55, Name: "Charity Event"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(55)).Return(int64(10), nil).Once()
				m.On("UpdateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:  "success update with empty name (service does not validate fields here)",
			actor: domain.Performer{ID: 10, Role: "performer"},
			event: &domain.Event{ID: 56, Name: ""},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(56)).Return(int64(10), nil).Once()
				m.On("UpdateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:  "success update with actor role not checked (service checks only ownerID)",
			actor: domain.Performer{ID: 10, Role: "user"},
			event: &domain.Event{ID: 57, Name: "Role Irrelevant"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(57)).Return(int64(10), nil).Once()
				m.On("UpdateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).Return(nil).Once()
			},
			wantErr: false,
		},

		{
			name:  "wrong owner => access denied",
			actor: domain.Performer{ID: 2},
			event: &domain.Event{ID: 88, Name: "Secret Show"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(88)).Return(int64(5), nil).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "UpdateEvent", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:  "wrong owner when actorID=0",
			actor: domain.Performer{ID: 0},
			event: &domain.Event{ID: 89, Name: "Zero Actor"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(89)).Return(int64(7), nil).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "UpdateEvent", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:  "ownerID=0 and actorID!=0 => access denied",
			actor: domain.Performer{ID: 10},
			event: &domain.Event{ID: 90, Name: "Owner Zero"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(90)).Return(int64(0), nil).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "UpdateEvent", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:  "negative ownerID returned => access denied",
			actor: domain.Performer{ID: 10},
			event: &domain.Event{ID: 91, Name: "Negative Owner"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(91)).Return(int64(-1), nil).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "UpdateEvent", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},

		{
			name:  "GetEventPerformerID error (db err)",
			actor: domain.Performer{ID: 1},
			event: &domain.Event{ID: 77},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(77)).
					Return(int64(0), errors.New("db err")).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "UpdateEvent", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:  "GetEventPerformerID error (timeout)",
			actor: domain.Performer{ID: 1},
			event: &domain.Event{ID: 78},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(78)).
					Return(int64(0), errors.New("timeout")).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "UpdateEvent", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:  "GetEventPerformerID error (not found)",
			actor: domain.Performer{ID: 1},
			event: &domain.Event{ID: 79},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(79)).
					Return(int64(0), errors.New("not found")).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "UpdateEvent", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},

		{
			name:  "UpdateEvent error (failed update)",
			actor: domain.Performer{ID: 11},
			event: &domain.Event{ID: 99},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(99)).Return(int64(11), nil).Once()
				m.On("UpdateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).
					Return(errors.New("failed update")).Once()
			},
			wantErr: true,
		},
		{
			name:  "UpdateEvent error (constraint violation)",
			actor: domain.Performer{ID: 11},
			event: &domain.Event{ID: 100, Name: "Constraint"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(100)).Return(int64(11), nil).Once()
				m.On("UpdateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).
					Return(errors.New("unique violation")).Once()
			},
			wantErr: true,
		},

		{
			name:  "nil event => may panic (recover in test)",
			actor: domain.Performer{ID: 1},
			event: nil,
			mockSetup: func(m *MockEventRepo) {
			},
			wantErr: true,
		},
		{
			name:  "panic inside GetEventPerformerID (recover in test)",
			actor: domain.Performer{ID: 10},
			event: &domain.Event{ID: 200, Name: "Boom Owner"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(200)).
					Run(func(args mock.Arguments) { panic("boom") }).
					Return(int64(0), nil).Once()
			},
			wantErr: true,
		},
		{
			name:  "panic inside UpdateEvent (recover in test)",
			actor: domain.Performer{ID: 10},
			event: &domain.Event{ID: 201, Name: "Boom Update"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(201)).Return(int64(10), nil).Once()
				m.On("UpdateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).
					Run(func(args mock.Arguments) { panic("boom") }).
					Return(nil).Once()
			},
			wantErr: true,
		},
	}

	for i := 0; i < 6; i++ {
		eventID := int64(300 + i)
		actorID := int64(700 + i)

		tests = append(tests, tc{
			name:  "generated success variant",
			actor: domain.Performer{ID: actorID, Role: "performer"},
			event: &domain.Event{ID: eventID, Name: "Generated"},
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, mock.AnythingOfType("int64")).
					Return(actorID, nil).Once()
				m.On("UpdateEvent", mock.Anything, mock.AnythingOfType("storage.Events")).
					Return(nil).Once()
			},
			wantErr: false,
		})
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockEventRepo)
			tc.mockSetup(repo)

			srv := NewEventService(repo, zap.NewNop())

			defer func() {
				if r := recover(); r != nil {
					assert.True(t, tc.wantErr, "unexpected panic: %v", r)
				}
			}()

			err := srv.UpdateEvent(context.Background(), tc.actor, tc.event)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tc.assertion != nil {
				tc.assertion(t, repo)
			}

			repo.AssertExpectations(t)
		})
	}
}
