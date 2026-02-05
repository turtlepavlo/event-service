package handler

import "github.com/turtlepavlo/event-service/internal/domain"

type ResponseConverter struct{}

func NewResponseConverter() *ResponseConverter {
	return &ResponseConverter{}
}

func (c *ResponseConverter) ToRespAddPromoCodes(ids []int64) AddPromoCodeResp {
	return AddPromoCodeResp{
		PromoCodeIDs: ids,
	}
}

func (c *ResponseConverter) ToRespMyPromoCodes(domains []domain.PromoCode) MyPromoCodesRes {
	return MyPromoCodesRes{
		PromoCodes: c.ToRespPromoCode(domains),
	}
}

func (c *ResponseConverter) ToRespPromoCode(domains []domain.PromoCode) []PromoCode {
	if len(domains) == 0 {
		return []PromoCode{}
	}
	result := make([]PromoCode, 0, len(domains))
	for i := range domains {
		result = append(result, PromoCode{
			Code:           domains[i].Code,
			Type:           domains[i].Type,
			Value:          domains[i].Value,
			Sector:         domains[i].Sector,
			ValidFrom:      domains[i].ValidFrom,
			ValidUntil:     domains[i].ValidUntil,
			BundleBuyCount: domains[i].BundleBuyCount,
			BundleGetCount: domains[i].BundleGetCount,
		})
	}
	return result
}
