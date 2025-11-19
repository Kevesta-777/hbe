package model

import (
	"time"
)

type StripeReport struct {
	Id                  int       `gorm:"id"`
	TransactionId       string    `gorm:"transaction_id"`
	PaymentRef          string    `gorm:"payment_ref"`
	MetaBookingId       string    `gorm:"meta_booking_id"`
	ItineraryId         int       `gorm:"itinerary_id"`
	BookingIds          string    `gorm:"booking_ids"`
	CreatedAt           time.Time `gorm:"created_at"`
	AvailableAt         time.Time `gorm:"available_at"`
	Amount              float32   `gorm:"amount"`
	Fee                 float32   `gorm:"fee"`
	NetAmount           float32   `gorm:"net_amount"`
	RefundAmount        float32   `gorm:"refund_amount"`
	ExchangeRate        float32   `gorm:"exchange_rate"`
	Currency            string    `gorm:"currency"`
	Description         string    `gorm:"description"`
	Customer            string    `gorm:"customer"`
	TransactionStatus   string    `gorm:"transaction_status"`
	PaymentStatus       string    `gorm:"payment_status"`
	Type                string    `gorm:"transaction_type"`
	FailureCode         string    `gorm:"failure_code"`
	FailureMessage      string    `gorm:"failure_message"`
	Paid                bool      `gorm:"paid"`
	Refunded            bool      `gorm:"refunded"`
	ReceiptUrl          string    `gorm:"receipt_url"`
	StatementDescriptor string    `gorm:"statement_descriptor"`
	Detail              string    `gorm:"detail"`
	UpdatedAt           time.Time `gorm:"updated_at"`

	IsError          int `json:"is_error"`
	IsMismatchAmount int `json:"is_mismatch_amount"`

	//itinerary informations
	ItineraryName   string    `gorm:"itnerary_name"`
	ItineraryStatus string    `gorm:"itinerary_status"`
	PaidAt          string    `gorm:"paid_at"`
	TotalCharge     string    `gorm:"total_charge"`
	FirstCheckIn    time.Time `gorm:"first_check_in"`
	LastCheckIn     time.Time `gorm:"last_check_in"`
	HotelNames      string    `gorm:"hotel_names"`
	HoldAt          string    `gorm:"hold_at"`
	Username        string    `gorm:"username"`
	Fullname        string    `gorm:"fullname"`
}

type StripeReportPage struct {
	Total    int             `json:"total"`
	Offset   int             `json:"offset"`
	PageSize int             `json:"pageSize"`
	List     []*StripeReport `json:"list"`
}

type StripeReportSearch struct {
	Limit         int    `json:"limit"`
	Offset        int    `json:"offset"`
	DateFrom      string `json:"dateFrom"`
	DateTo        string `json:"dateTo"`
	ProfileId     int    `json:"profileId"`
	ProviderId    int    `json:"providerId"`
	MismatchPrice bool   `json:"mismatchPrice"`
}
