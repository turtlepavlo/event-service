package service

import (
	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/storage"
)

const statusCreated = "created"

type converte struct{}

func (c converte) toRepoEventModel(event *domain.Event) storage.Events {
	return storage.Events{
		ID:            event.ID,
		PerformerID:   event.PerformerID,
		VenueID:       event.VenueID,
		Name:          event.Name,
		DateStart:     event.DateStart,
		IsSoldOut:     event.IsSoldOut,
		DatePost:      event.DatePost,
		DateSaleStart: event.DateSaleStart,
		MaxPriceCof:   event.MaxPriceCof,
		MinPriceCof:   event.MinPriceCof,
	}
}

func (c converte) toRepoTickets(eventID int64, venueID int64, sectors []domain.TicketSector) []storage.Tickets {
	var tickets []storage.Tickets
	for _, s := range sectors {
		for row := int64(1); row <= s.RowsCount; row++ {
			for seat := int64(1); seat <= s.SeatsPerRow; seat++ {
				tickets = append(tickets, storage.Tickets{
					EventID:    eventID,
					VenueID:    venueID,
					SectorName: s.Name,
					RowNo:      row,
					SeatNo:     seat,
					Price:      s.Price,
					Status:     statusCreated,
				})
			}
		}
	}
	return tickets
}
