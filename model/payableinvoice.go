package model

import (
	"time"
)

type PayableInvoice struct {
	Id                     int       `json:"id"`
	BookingId              int       `json:"bookingId" gorm:"column:booking_id"`
	Amount                 float32   `json:"amount" gorm:"column:amount"`
	PaidAt             	   time.Time `json:"paid_at"`
	CreatedAt              time.Time `json:"created_at"`
}
