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

func (c converte) ToStoragePromos(domains []domain.Promo) []storage.PromoCodes {
	if len(domains) == 0 {
		return nil
	}
	res := make([]storage.PromoCodes, len(domains))
	for i := range domains {
		res[i] = storage.PromoCodes{
			ID:         domains[i].ID,
			EventID:    domains[i].EventID,
			Code:       domains[i].Code,
			Type:       domains[i].Type,
			Value:      domains[i].Value,
			SectorName: domains[i].Sector,
		}
	}
	return res
}

func (c converte) ToStorageEarly(domains []domain.Early) []storage.EarlyPromos {
	if len(domains) == 0 {
		return nil
	}
	res := make([]storage.EarlyPromos, len(domains))
	for i := range domains {
		res[i] = storage.EarlyPromos{
			ID:         domains[i].ID,
			EventID:    domains[i].EventID,
			Code:       domains[i].Code,
			Type:       domains[i].Type,
			Value:      domains[i].Value,
			SectorName: domains[i].Sector,
			ValidUntil: domains[i].ValidUntil,
		}
	}
	return res
}

func (c converte) ToStorageBundles(domains []domain.Bundle) []storage.BundlePromos {
	if len(domains) == 0 {
		return nil
	}
	res := make([]storage.BundlePromos, len(domains))
	for i := range domains {
		res[i] = storage.BundlePromos{
			ID:         domains[i].ID,
			EventID:    domains[i].EventID,
			Code:       domains[i].Code,
			SectorName: domains[i].Sector,
			BuyCount:   domains[i].BuyCount,
			GetCount:   domains[i].GetCount,
		}
	}
	return res
}

func (c converte) ToStoragePromoSet(domains domain.PromoSet) storage.PromoSet {
	return storage.PromoSet{
		Promos:  c.ToStoragePromos(domains.Promos),
		Early:   c.ToStorageEarly(domains.Early),
		Bundles: c.ToStorageBundles(domains.Bundles),
	}
}

func (c converte) ToStoragePromoFilter(d domain.PromoFilter) storage.PromoFilter {
	return storage.PromoFilter{
		EventID: d.EventID,
		Limit:   d.Limit,
		Offset:  d.Offset,
	}
}

func (c converte) ToStorageTicketTransfer(d domain.TicketTransfer) storage.TicketTransfer {
	return storage.TicketTransfer{
		TicketID:   d.TicketID,
		FromUserID: d.FromUserID,
		ToUserID:   d.ToUserID,
	}
}

func (c converte) ToDomainPromos(st []storage.PromoCodes) []domain.Promo {
	if len(st) == 0 {
		return []domain.Promo{}
	}
	res := make([]domain.Promo, len(st))
	for i := range st {
		res[i] = domain.Promo{
			ID:      st[i].ID,
			EventID: st[i].EventID,
			Code:    st[i].Code,
			Type:    st[i].Type,
			Value:   st[i].Value,
			Sector:  st[i].SectorName,
		}
	}
	return res
}

func (c converte) ToDomainEarly(st []storage.EarlyPromos) []domain.Early {
	if len(st) == 0 {
		return []domain.Early{}
	}
	res := make([]domain.Early, len(st))
	for i := range st {
		res[i] = domain.Early{
			ID:         st[i].ID,
			EventID:    st[i].EventID,
			Code:       st[i].Code,
			Type:       st[i].Type,
			Value:      st[i].Value,
			Sector:     st[i].SectorName,
			ValidUntil: st[i].ValidUntil,
		}
	}
	return res
}

func (c converte) ToDomainBundles(st []storage.BundlePromos) []domain.Bundle {
	if len(st) == 0 {
		return []domain.Bundle{}
	}
	res := make([]domain.Bundle, len(st))
	for i := range st {
		res[i] = domain.Bundle{
			ID:       st[i].ID,
			EventID:  st[i].EventID,
			Code:     st[i].Code,
			Sector:   st[i].SectorName,
			BuyCount: st[i].BuyCount,
			GetCount: st[i].GetCount,
		}
	}
	return res
}

func (c converte) ToDomainPromoSet(st storage.PromoSet) domain.PromoSet {
	return domain.PromoSet{
		Promos:  c.ToDomainPromos(st.Promos),
		Early:   c.ToDomainEarly(st.Early),
		Bundles: c.ToDomainBundles(st.Bundles),
	}
}

func (c converte) ToDomainPromoIDs(st storage.PromoIDs) domain.PromoIDs {
	return domain.PromoIDs{
		Promos:  st.Promos,
		Early:   st.Early,
		Bundles: st.Bundles,
	}
}
