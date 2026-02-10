package handler

import "github.com/turtlepavlo/event-service/internal/domain"

type ResponseConverter struct{}

func NewResponseConverter() *ResponseConverter {
	return &ResponseConverter{}
}

func (c *ResponseConverter) ToRespAddPromos(ids domain.PromoIDs) AddPromoResp {
	return AddPromoResp{
		PromoIDs:  ids.Promos,
		EarlyIDs:  ids.Early,
		BundleIDs: ids.Bundles,
	}
}

func (c *ResponseConverter) ToRespMyPromos(domains domain.PromoSet) MyPromosRes {
	return MyPromosRes{
		Promos:  c.ToRespPromos(domains.Promos),
		Early:   c.ToRespEarly(domains.Early),
		Bundles: c.ToRespBundles(domains.Bundles),
	}
}

func (c *ResponseConverter) ToRespPromos(domains []domain.Promo) []Promo {
	if len(domains) == 0 {
		return []Promo{}
	}
	result := make([]Promo, len(domains))
	for i := range domains {
		result[i] = Promo{
			Code:   domains[i].Code,
			Type:   domains[i].Type,
			Value:  domains[i].Value,
			Sector: domains[i].Sector,
		}
	}
	return result
}

func (c *ResponseConverter) ToRespEarly(domains []domain.Early) []Early {
	if len(domains) == 0 {
		return []Early{}
	}
	result := make([]Early, len(domains))
	for i := range domains {
		result[i] = Early{
			Code:       domains[i].Code,
			Type:       domains[i].Type,
			Value:      domains[i].Value,
			Sector:     domains[i].Sector,
			ValidUntil: domains[i].ValidUntil,
		}
	}
	return result
}

func (c *ResponseConverter) ToRespBundles(domains []domain.Bundle) []Bundle {
	if len(domains) == 0 {
		return []Bundle{}
	}
	result := make([]Bundle, len(domains))
	for i := range domains {
		result[i] = Bundle{
			Code:     domains[i].Code,
			Sector:   domains[i].Sector,
			BuyCount: domains[i].BuyCount,
			GetCount: domains[i].GetCount,
		}
	}
	return result
}
