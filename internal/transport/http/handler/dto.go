package handler

import "time"

type (
	CreateEventRequest struct {
		VenueID       int64     `json:"venue_id" example:"33"`
		Name          string    `json:"name" example:"Grand Rock Concert"`
		DateStart     time.Time `json:"date_start" example:"2026-10-05T19:30:00Z"`
		PostDate      time.Time `json:"post_date" example:"2026-09-01T10:00:00Z"`
		SaleStartDate time.Time `json:"sale_start_date" example:"2026-09-05T09:00:00Z"`
		MaxPriceCof   float64   `json:"max_price_cof" example:"2.5"`
		MinPriceCof   float64   `json:"min_price_cof" example:"1.0"`

		Constructor []TicketConstructor `json:"constructor,omitempty"`
	}

	CreateEventResponse struct {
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

type UpdateEventRequest struct {
	EventID     int64     `json:"event_id" example:"5501"`
	Name        string    `json:"name" example:"Grand Rock Concert - Rescheduled"`
	DateStart   time.Time `json:"date_start" example:"2026-10-06T19:30:00Z"`
	MaxPriceCof float64   `json:"max_price_cof" example:"3.0"`
	MinPriceCof float64   `json:"min_price_cof" example:"1.2"`
}
