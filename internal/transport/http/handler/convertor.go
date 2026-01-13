package handler

import (
	"github.com/turtlepavlo/event-service/internal/domain"
)

type Converter struct{}

func NewConverter() *Converter {
	return &Converter{}
}

func (c *Converter) ToDomainCreateEvent(req CreateEventRequest) *domain.Event {
	return &domain.Event{
		VenueID:       req.VenueID,
		Name:          req.Name,
		StartDate:     req.DateStart,
		PostDate:      req.PostDate,
		SaleStartDate: req.SaleStartDate,
		MaxPriceCof:   req.MaxPriceCof,
		MinPriceCof:   req.MinPriceCof,
	}
}

func (c *Converter) ToDomainUpdateEvent(req UpdateEventRequest) *domain.Event {
	return &domain.Event{
		ID:          req.EventID,
		Name:        req.Name,
		StartDate:   req.DateStart,
		MaxPriceCof: req.MaxPriceCof,
		MinPriceCof: req.MinPriceCof,
	}
}

func (c *Converter) ToDomainTicketSectors(constructor []TicketConstructor) []domain.TicketSector {
	sectors := make([]domain.TicketSector, 0, len(constructor))
	for _, item := range constructor {
		sectors = append(sectors, domain.TicketSector{
			Name:        item.Name,
			Type:        item.Type,
			Price:       item.Price,
			RowsCount:   item.RowsCount,
			SeatsPerRow: item.SeatsPerRow,
		})
	}
	return sectors
}
