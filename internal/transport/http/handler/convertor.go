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
		DateStart:     req.DateStart,
		DatePost:      req.DatePost,
		DateSaleStart: req.DateSaleStart,
		MaxPriceCof:   req.MaxPriceCof,
		MinPriceCof:   req.MinPriceCof,
	}
}

func (c *Converter) ToDomainUpdateEvent(req UpdateEventRequest) *domain.Event {
	return &domain.Event{
		ID:          req.EventID,
		Name:        req.Name,
		DateStart:   req.DateStart,
		MaxPriceCof: req.MaxPriceCof,
		MinPriceCof: req.MinPriceCof,
	}
}

func (c *Converter) ToDomainTicketSectors(configs []TicketConfig) []domain.TicketSector {
	sectors := make([]domain.TicketSector, 0, len(configs))
	for _, cfg := range configs {
		sectors = append(sectors, domain.TicketSector{
			Name:        cfg.Name,
			Type:        cfg.Type,
			Price:       cfg.Price,
			RowsCount:   cfg.RowsCount,
			SeatsPerRow: cfg.SeatsPerRow,
		})
	}
	return sectors
}
