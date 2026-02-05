package domain

import "time"

type PromoCode struct {
	ID             int64
	EventID        int64
	Sector         string
	Code           string
	Type           string
	Value          float64
	ValidFrom      time.Time
	ValidUntil     time.Time
	BundleBuyCount int64
	BundleGetCount int64
}

type PromoFilter struct {
	EventID int64
	Limit   int64
	Offset  int64
}
