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

func (c converte) ToStorageEvent(d *domain.Event) storage.Events {
	return storage.Events{
		ID:            d.ID,
		PerformerID:   d.PerformerID,
		VenueID:       d.VenueID,
		Name:          d.Name,
		DateStart:     d.StartDate,
		PostDate:      d.PostDate,
		SaleStartDate: d.SaleStartDate,
		MaxPriceCof:   d.MaxPriceCof,
		MinPriceCof:   d.MinPriceCof,
	}
}

func (c converte) ToStoragePromoCodes(domains []domain.PromoCode) []storage.PromoCodes {
	if len(domains) == 0 {
		return nil
	}
	res := make([]storage.PromoCodes, len(domains))
	for i := range domains {
		res[i] = storage.PromoCodes{
			ID:             domains[i].ID,
			EventID:        domains[i].EventID,
			Code:           domains[i].Code,
			Type:           domains[i].Type,
			Value:          domains[i].Value,
			SectorName:     domains[i].Sector,
			ValidFrom:      domains[i].ValidFrom,
			ValidUntil:     domains[i].ValidUntil,
			BundleBuyCount: domains[i].BundleBuyCount,
			BundleGetCount: domains[i].BundleGetCount,
		}
	}
	return res
}

func (c converte) ToDomainPromoCodes(st []storage.PromoCodes) []domain.PromoCode {
	if len(st) == 0 {
		return []domain.PromoCode{}
	}
	res := make([]domain.PromoCode, len(st))
	for i := range st {
		res[i] = domain.PromoCode{
			ID:             st[i].ID,
			EventID:        st[i].EventID,
			Code:           st[i].Code,
			Type:           st[i].Type,
			Value:          st[i].Value,
			Sector:         st[i].SectorName,
			ValidFrom:      st[i].ValidFrom,
			ValidUntil:     st[i].ValidUntil,
			BundleBuyCount: st[i].BundleBuyCount,
			BundleGetCount: st[i].BundleGetCount,
		}
	}
	return res
}
