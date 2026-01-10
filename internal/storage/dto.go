package storage

import (
	"time"
)

type Events struct {
	ID            int64     `gorm:"primaryKey;column:id;autoIncrement"`
	PerformerID   int64     `gorm:"column:performer_id"`
	VenueID       int64     `gorm:"column:venue_id"`
	Name          string    `gorm:"column:name"`
	DateStart     time.Time `gorm:"column:date_start"`
	IsSoldOut     bool      `gorm:"column:is_sold_out;default:false"`
	DatePost      time.Time `gorm:"column:date_post"`
	DateSaleStart time.Time `gorm:"column:date_sale_start"`
	MaxPriceCof   float64   `gorm:"column:max_price_cof"`
	MinPriceCof   float64   `gorm:"column:min_price_cof"`
}

type Tickets struct {
	ID         int64     `gorm:"primaryKey;column:id;autoIncrement"`
	EventID    int64     `gorm:"column:event_id"`
	VenueID    int64     `gorm:"column:venue_id"`
	SectorName string    `gorm:"column:sector_name"`
	RowNo      int64     `gorm:"column:row_no"`
	SeatNo     int64     `gorm:"column:seat_no"`
	Price      int64     `gorm:"column:price"`
	Status     string    `gorm:"column:status;default:created"`
	UserID     *int64    `gorm:"column:user_id;default:null"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
}
