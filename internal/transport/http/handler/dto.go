package handler

import "time"

type (
	CreateEventReq struct {
		VenueID       int64     `json:"venue_id" example:"33"`
		Name          string    `json:"name" example:"Grand Rock Concert"`
		DateStart     time.Time `json:"date_start" example:"2026-10-05T19:30:00Z"`
		PostDate      time.Time `json:"post_date" example:"2026-09-01T10:00:00Z"`
		SaleStartDate time.Time `json:"sale_start_date" example:"2026-09-05T09:00:00Z"`
		MaxPriceCof   float64   `json:"max_price_cof" example:"2.5"`
		MinPriceCof   float64   `json:"min_price_cof" example:"1.0"`

		Constructor []TicketConstructor `json:"constructor,omitempty"`
		PromoCodes  []PromoCode         `json:"promo_codes,omitempty"`
	}

	CreateEventResp struct {
		EventID int64 `json:"event_id" example:"5501"`
	}
)

type TicketConstructor struct {
	Name        string `json:"name" example:"VIP"`
	Type        string `json:"type" example:"vip"`
	Price       int64  `json:"price" example:"5000"`
	RowsCount   int64  `json:"rows_count" example:"3"`
	SeatsPerRow int64  `json:"seats_per_row" example:"12"`
}

type UpdateEventReq struct {
	EventID     int64     `json:"event_id" example:"5501"`
	Name        string    `json:"name" example:"Grand Rock Concert - Rescheduled"`
	DateStart   time.Time `json:"date_start" example:"2026-10-06T19:30:00Z"`
	MaxPriceCof float64   `json:"max_price_cof" example:"3.0"`
	MinPriceCof float64   `json:"min_price_cof" example:"1.2"`
}

type PromoCode struct {
	Code           string    `json:"code" example:"EARLYBIRD"`
	Type           string    `json:"type" example:"percent"`
	Value          float64   `json:"value" example:"10.0"`
	Sector         string    `json:"sector,omitempty" example:"VIP"`
	ValidFrom      time.Time `json:"valid_from,omitempty"`
	ValidUntil     time.Time `json:"valid_until,omitempty"`
	BundleBuyCount int64     `json:"bundle_buy_count,omitempty" example:"2"`
	BundleGetCount int64     `json:"bundle_get_count,omitempty" example:"1"`
}

type (
	MyPromoCodesReq struct {
		EventID int64 `json:"event_id,omitempty" example:"5501"`
		Limit   int64 `json:"limit" example:"10"`
		Offset  int64 `json:"offset" example:"0"`
	}

	MyPromoCodesRes struct {
		PromoCodes []PromoCode `json:"promo_codes"`
	}
)

type (
	AddPromoCodeReq struct {
		EventID int64       `json:"event_id" example:"5501"`
		Promos  []PromoCode `json:"promos"`
	}

	AddPromoCodeResp struct {
		PromoCodeIDs []int64 `json:"promo_code_ids" example:"[88, 89]"`
	}
)
