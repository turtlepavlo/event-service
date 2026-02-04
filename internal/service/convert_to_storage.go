package service

import (
	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/storage"
)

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
	var count int
	for _, s := range sectors {
		count += int(s.RowsCount * s.SeatsPerRow)
	}
	tickets := make([]storage.Tickets, count)
	var i int
	for _, s := range sectors {
		base := storage.Tickets{
			VenueID:    venueID,
			SectorName: s.Name,
			Price:      s.Price,
			Status:     StatusCreated,
			UserID:     0,
		}
		rows := int(s.RowsCount)
		seats := int(s.SeatsPerRow)
		for r := 0; r < rows; r++ {
			rowNum := int64(r + 1)
			for st := 0; st < seats; st++ {
				tickets[i] = base
				tickets[i].RowNumber = rowNum
				tickets[i].SeatNumber = int64(st + 1)
				i++
			}
		}
	}

	return tickets
}
