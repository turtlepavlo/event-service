package domain

import (
	"time"
)

type Event struct {
	ID            int64
	PerformerID   int64
	VenueID       int64
	Name          string
	DateStart     time.Time
	DatePost      time.Time
	DateSaleStart time.Time
	IsSoldOut     bool
	MaxPriceCof   float64
	MinPriceCof   float64
}
