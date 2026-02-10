package domain

import "time"

type Promo struct {
	ID      int64
	EventID int64
	Sector  string
	Code    string
	Type    string
	Value   float64
}

type Early struct {
	ID         int64
	EventID    int64
	Sector     string
	Code       string
	Type       string
	Value      float64
	ValidUntil time.Time
}

type Bundle struct {
	ID       int64
	EventID  int64
	Sector   string
	Code     string
	BuyCount int64
	GetCount int64
}

type PromoSet struct {
	EventID int64
	Promos  []Promo
	Early   []Early
	Bundles []Bundle
}

type PromoIDs struct {
	Promos  []int64
	Early   []int64
	Bundles []int64
}

type PromoFilter struct {
	EventID int64
	Limit   int64
	Offset  int64
}
