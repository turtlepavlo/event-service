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

func TestEventService_AddTicketConfig(t *testing.T) {
	makeSectors := func(names ...string) []domain.TicketSector {
		out := make([]domain.TicketSector, 0, len(names))
		for _, n := range names {
			out = append(out, domain.TicketSector{Name: n})
		}
		return out
	}

	type tc struct {
		name      string
		actor     domain.Performer
		eventID   int64
		sectors   []domain.TicketSector
		mockSetup func(m *MockEventRepo)
		assertion func(t *testing.T, m *MockEventRepo)
		wantErr   bool
	}

	tests := []tc{
		{
			name:    "success generate tickets (2 sectors)",
			actor:   domain.Performer{ID: 1},
			eventID: 100,
			sectors: makeSectors("A", "B"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(100)).Return(int64(1), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(100)).Return(int64(300), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:    "success with VIP sector",
			actor:   domain.Performer{ID: 10},
			eventID: 101,
			sectors: makeSectors("VIP"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(101)).Return(int64(10), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(101)).Return(int64(500), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:    "success with empty sectors (service does not validate sectors)",
			actor:   domain.Performer{ID: 11},
			eventID: 102,
			sectors: nil,
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(102)).Return(int64(11), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(102)).Return(int64(501), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:    "success with venueID=0 (service does not validate venueID)",
			actor:   domain.Performer{ID: 12},
			eventID: 103,
			sectors: makeSectors("A"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(103)).Return(int64(12), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(103)).Return(int64(0), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).Return(nil).Once()
			},
			wantErr: false,
		},

		{
			name:    "owner mismatch => access denied (CreateTickets must NOT be called)",
			actor:   domain.Performer{ID: 2},
			eventID: 200,
			sectors: makeSectors("A"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(200)).Return(int64(3), nil).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "GetVenueID", mock.Anything, mock.Anything)
				m.AssertNotCalled(t, "CreateTickets", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:    "owner mismatch when actor id is zero",
			actor:   domain.Performer{ID: 0},
			eventID: 201,
			sectors: makeSectors("A"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(201)).Return(int64(999), nil).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "GetVenueID", mock.Anything, mock.Anything)
				m.AssertNotCalled(t, "CreateTickets", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:    "GetEventPerformerID returns error => stop",
			actor:   domain.Performer{ID: 3},
			eventID: 202,
			sectors: makeSectors("A"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(202)).Return(int64(0), errors.New("db read error")).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "GetVenueID", mock.Anything, mock.Anything)
				m.AssertNotCalled(t, "CreateTickets", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},

		{
			name:    "GetVenueID fails => stop before CreateTickets",
			actor:   domain.Performer{ID: 1},
			eventID: 300,
			sectors: makeSectors("A", "B"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(300)).Return(int64(1), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(300)).Return(int64(0), errors.New("venue not found")).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "CreateTickets", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},
		{
			name:    "GetVenueID timeout-like error",
			actor:   domain.Performer{ID: 1},
			eventID: 301,
			sectors: makeSectors("A"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(301)).Return(int64(1), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(301)).Return(int64(0), errors.New("timeout")).Once()
			},
			assertion: func(t *testing.T, m *MockEventRepo) {
				m.AssertNotCalled(t, "CreateTickets", mock.Anything, mock.Anything)
			},
			wantErr: true,
		},

		{
			name:    "CreateTickets fails",
			actor:   domain.Performer{ID: 1},
			eventID: 400,
			sectors: makeSectors("VIP"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(400)).Return(int64(1), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(400)).Return(int64(500), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).
					Return(errors.New("db error")).Once()
			},
			wantErr: true,
		},
		{
			name:    "CreateTickets fails with constraint-like error",
			actor:   domain.Performer{ID: 2},
			eventID: 401,
			sectors: makeSectors("A", "B", "C"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(401)).Return(int64(2), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(401)).Return(int64(501), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).
					Return(errors.New("unique violation")).Once()
			},
			wantErr: true,
		},

		{
			name:    "panic inside CreateTickets (recover in test)",
			actor:   domain.Performer{ID: 9},
			eventID: 900,
			sectors: makeSectors("A"),
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, int64(900)).Return(int64(9), nil).Once()
				m.On("GetVenueID", mock.Anything, int64(900)).Return(int64(999), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).
					Run(func(args mock.Arguments) { panic("boom") }).
					Return(nil).Once()
			},
			wantErr: true,
		},
	}

	for i := 0; i < 6; i++ {
		eventID := int64(1000 + i)
		actorID := int64(50 + i)

		sectorSet := makeSectors("A")
		if i%2 == 0 {
			sectorSet = makeSectors("A", "B")
		}
		if i%3 == 0 {
			sectorSet = makeSectors("VIP", "A")
		}

		tests = append(tests, tc{
			name:    "generated success variant",
			actor:   domain.Performer{ID: actorID},
			eventID: eventID,
			sectors: sectorSet,
			mockSetup: func(m *MockEventRepo) {
				m.On("GetEventPerformerID", mock.Anything, mock.AnythingOfType("int64")).
					Return(actorID, nil).Once()
				m.On("GetVenueID", mock.Anything, mock.AnythingOfType("int64")).
					Return(int64(700+i), nil).Once()
				m.On("CreateTickets", mock.Anything, mock.AnythingOfType("[]storage.Tickets")).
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

			err := srv.AddTicketConfig(context.Background(), tc.actor, tc.eventID, tc.sectors)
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
