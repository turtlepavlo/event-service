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
		DateStart:     event.StartDate,
		SoldOut:       event.SoldOut,
		PostDate:      event.PostDate,
		SaleStartDate: event.SaleStartDate,
		MaxPriceCof:   event.MaxPriceCof,
		MinPriceCof:   event.MinPriceCof,
	}
}

func (c converte) toRepoTickets(venueID int64, sectors []domain.TicketSector) []storage.Tickets {
	var tickets []storage.Tickets
	for _, s := range sectors {
		for row := int64(1); row <= s.RowsCount; row++ {
			for seat := int64(1); seat <= s.SeatsPerRow; seat++ {
				tickets = append(tickets, storage.Tickets{
					EventID:    0,
					VenueID:    venueID,
					SectorName: s.Name,
					RowNumber:  row,
					SeatNumber: seat,
					Price:      s.Price,
					Status:     statusCreated,
					UserID:     0,
				})
			}
		}
	}
	return tickets
}
