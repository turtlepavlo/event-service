package handler

import (
	"github.com/turtlepavlo/event-service/internal/domain"
)

type RequestConverter struct{}

func NewRequestConverter() *RequestConverter {
	return &RequestConverter{}
}

func (c *RequestConverter) ToDomainCreateEvent(req CreateEventReq) *domain.Event {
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

func (c *RequestConverter) ToDomainUpdateEvent(req UpdateEventReq) *domain.Event {
	return &domain.Event{
		ID:          req.EventID,
		Name:        req.Name,
		StartDate:   req.DateStart,
		MaxPriceCof: req.MaxPriceCof,
		MinPriceCof: req.MinPriceCof,
	}
}

func (c *RequestConverter) ToDomainTicketSectors(constructor []TicketConstructor) []domain.TicketSector {
	if len(constructor) == 0 {
		return nil
	}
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

func (c *RequestConverter) ToDomainPromoCode(dto PromoCode) domain.PromoCode {
	return domain.PromoCode{
		Code:           dto.Code,
		Type:           dto.Type,
		Value:          dto.Value,
		Sector:         dto.Sector,
		ValidFrom:      dto.ValidFrom,
		ValidUntil:     dto.ValidUntil,
		BundleBuyCount: dto.BundleBuyCount,
		BundleGetCount: dto.BundleGetCount,
	}
}

func (c *RequestConverter) ToDomainPromoCodes(dtos []PromoCode, eventID int64) []domain.PromoCode {
	if len(dtos) == 0 {
		return nil
	}
	result := make([]domain.PromoCode, 0, len(dtos))
	for _, dto := range dtos {
		domainModel := c.ToDomainPromoCode(dto)
		domainModel.EventID = eventID
		result = append(result, domainModel)
	}

	return result
}

func (c *RequestConverter) ToDomainPromoFilter(req MyPromoCodesReq) domain.PromoFilter {
	return domain.PromoFilter{
		EventID: req.EventID,
		Limit:   req.Limit,
		Offset:  req.Offset,
	}
}
