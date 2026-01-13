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
	"github.com/turtlepavlo/event-service/internal/storage"
)

func TestEventService_CreateEventWithTickets(t *testing.T) {
	now := time.Now()

	makeSectors := func() []domain.TicketSector {
		return []domain.TicketSector{
			{
				Name:        "A",
				Type:        "standard",
				Price:       1000,
				RowsCount:   2,
				SeatsPerRow: 3,
			},
			{
				Name:        "VIP",
				Type:        "vip",
				Price:       2500,
				RowsCount:   1,
				SeatsPerRow: 2,
			},
		}
	}

	tests := []struct {
		name      string
		actor     domain.Performer
		event     *domain.Event
		sectors   []domain.TicketSector
		mockSetup func(m *MockEventRepo)
		wantErr   bool
	}{
		{
			name:    "success basic (event + tickets)",
			actor:   domain.Performer{ID: 1, Role: "performer"},
			event:   &domain.Event{VenueID: 20, Name: "Rock Fest", StartDate: now.Add(24 * time.Hour)},
			sectors: makeSectors(),
			mockSetup: func(m *MockEventRepo) {
				expectedTickets := int(2*3 + 1*2)

				m.On(
					"CreateEventWithTickets",
					mock.Anything,
					mock.MatchedBy(func(e storage.Events) bool {
						return e.Name == "Rock Fest" &&
							e.VenueID == 20 &&
							e.PerformerID == 1
					}),
					mock.MatchedBy(func(t []storage.Tickets) bool {
						if len(t) != expectedTickets {
							return false
						}
						for _, tt := range t {
							if tt.VenueID != 20 {
								return false
							}
							if tt.Status != "created" {
								return false
							}
							if tt.UserID != 0 {
								return false
							}
						}
						return true
					}),
				).Return(int64(100), nil).Once()
			},
			wantErr: false,
		},

		{
			name:    "non performer forbidden",
			actor:   domain.Performer{ID: 2, Role: "user"},
			event:   &domain.Event{VenueID: 20, Name: "Jazz Night", StartDate: now.Add(24 * time.Hour)},
			sectors: makeSectors(),
			mockSetup: func(m *MockEventRepo) {
			},
			wantErr: true,
		},

		{
			name:    "actor role uppercase PERFORMER (forbidden, case-sensitive)",
			actor:   domain.Performer{ID: 3, Role: "PERFORMER"},
			event:   &domain.Event{VenueID: 20, Name: "Case Sensitivity", StartDate: now.Add(24 * time.Hour)},
			sectors: makeSectors(),
			mockSetup: func(m *MockEventRepo) {
			},
			wantErr: true,
		},

		{
			name:    "nil event",
			actor:   domain.Performer{ID: 4, Role: "performer"},
			event:   nil,
			sectors: makeSectors(),
			mockSetup: func(m *MockEventRepo) {
			},
			wantErr: true,
		},

		{
			name:    "past date",
			actor:   domain.Performer{ID: 5, Role: "performer"},
			event:   &domain.Event{VenueID: 20, Name: "Retro Party", StartDate: now.Add(-48 * time.Hour)},
			sectors: makeSectors(),
			mockSetup: func(m *MockEventRepo) {
			},
			wantErr: true,
		},

		{
			name:    "repo failure",
			actor:   domain.Performer{ID: 6, Role: "performer"},
			event:   &domain.Event{VenueID: 20, Name: "Indie Show", StartDate: now.Add(4 * time.Hour)},
			sectors: makeSectors(),
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEventWithTickets", mock.Anything, mock.AnythingOfType("storage.Events"), mock.AnythingOfType("[]storage.Tickets")).
					Return(int64(0), errors.New("db failure")).Once()
			},
			wantErr: true,
		},

		{
			name:    "repo panic simulated (recover in test)",
			actor:   domain.Performer{ID: 7, Role: "performer"},
			event:   &domain.Event{VenueID: 20, Name: "Panic Sim", StartDate: now.Add(4 * time.Hour)},
			sectors: makeSectors(),
			mockSetup: func(m *MockEventRepo) {
				m.On("CreateEventWithTickets", mock.Anything, mock.Anything, mock.Anything).
					Run(func(args mock.Arguments) { panic("unexpected panic") }).
					Return(int64(0), nil).Once()
			},
			wantErr: true,
		},

		{
			name:    "empty sectors (allowed) => repo called with empty tickets slice",
			actor:   domain.Performer{ID: 8, Role: "performer"},
			event:   &domain.Event{VenueID: 20, Name: "No Sectors", StartDate: now.Add(24 * time.Hour)},
			sectors: nil,
			mockSetup: func(m *MockEventRepo) {
				m.On(
					"CreateEventWithTickets",
					mock.Anything,
					mock.AnythingOfType("storage.Events"),
					mock.MatchedBy(func(t []storage.Tickets) bool { return len(t) == 0 }),
				).Return(int64(777), nil).Once()
			},
			wantErr: false,
		},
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

			_, err := srv.CreateEventWithTickets(context.Background(), tc.actor, tc.event, tc.sectors)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tc.actor.Role != "performer" || tc.event == nil || (tc.event != nil && tc.event.StartDate.Before(time.Now())) {
				repo.AssertNotCalled(t, "CreateEventWithTickets", mock.Anything, mock.Anything, mock.Anything)
			}

			repo.AssertExpectations(t)
		})
	}
}
