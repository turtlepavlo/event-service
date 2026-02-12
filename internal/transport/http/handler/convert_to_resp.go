package handler

import "github.com/turtlepavlo/event-service/internal/domain"

type ResponseConverter struct{}

func NewResponseConverter() *ResponseConverter {
	return &ResponseConverter{}
}

func (c *ResponseConverter) ToRespAddPromos(promoIDs []int64, earlyIDs []int64, bundleIDs []int64) AddPromoResp {
	return AddPromoResp{
		PromoIDs:  promoIDs,
		EarlyIDs:  earlyIDs,
		BundleIDs: bundleIDs,
	}
}

func (c *ResponseConverter) ToRespMyPromos(promos []domain.Promo, early []domain.Early, bundles []domain.Bundle) MyPromosRes {
	return MyPromosRes{
		Promos:  c.ToRespPromos(promos),
		Early:   c.ToRespEarly(early),
		Bundles: c.ToRespBundles(bundles),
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
