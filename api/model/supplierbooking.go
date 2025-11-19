package model

import (
	"roomres/repository"
	"time"
)

type SupplierBooking struct {
	Id          int    `json:"id"`
	ProviderId  int    `json:"provider_id"`
	ProfileId   int    `json:"profile_id"`
	Ref         string `json:"ref"`
	InternalRef string `json:"internal_ref"`

	CheckIn     time.Time `json:"check_in" gorm:"column:check_in"`
	CheckOut    time.Time `json:"check_out" gorm:"column:check_out"`
	BookingDate time.Time `json:"booking_date"`

	HotelSupplierRef string `json:"hotel_supplier_ref"`
	HotelName        string `json:"hotel_name"`
	CityName         string `json:"city_name"`

	StatusRaw string `json:"status_raw"`
	Status    int    `json:"status"`

	NoRooms int `json:"no_rooms"`

	Total            float32 `json:"total" gorm:"column:total"`
	Refunded         float32 `json:"refunded" gorm:"column:refunded"`
	Currency         string  `json:"currency"`
	FreeCancellation string  `json:"freeCancellation" gorm:"column:free_cancellation"`
	CancelPolicies   string  `json:"cancelPolicies" gorm:"column:cancel_policies"`
	BookingId        int     `json:"booking_id"`

	IsError                int `json:"is_error"`
	IsMismatchAmount       int `json:"is_mismatch_amount"`
	IsMismatchCancellation int `json:"is_mismatch_cancellation"`

	ProviderName    string                     `json:"providerName" gorm:"column:providername"`
	MyCheckIn       time.Time                  `json:"my_check_in" gorm:"column:mycheckin"`
	MyCheckOut      time.Time                  `json:"my_check_out" gorm:"column:mycheckout"`
	MyProviderTotal float32                    `json:"my_provider_total" gorm:"column:myprovidertotal"`
	MyDetail        string                     `json:"-" gorm:"column:mydetail"`
	MyDetailInfo    *repository.BookingDetails `json:"myDetailInfo"`
}

type SupplierBookingPage struct {
	Total       int                `json:"total"`
	Offset      int                `json:"offset"`
	PageSize    int                `json:"pageSize"`
	BookingList []*SupplierBooking `json:"bookingList"`
}

type SupplierBookingSearch struct {
	QueryList *SupplierBookingRequest `json:"queryList"`
	Limit     int                     `json:"limit"`
	Offset    int                     `json:"offset"`
}

type SupplierBookingRequest struct {
	ForMatch               string    `json:"forMatch"`
	ProfileId              int       `json:"profileId"`
	ProviderId             int       `json:"providerId"`
	DateFrom               time.Time `json:"dateFrom"`
	DateTo                 time.Time `json:"dateTo"`
	IsError                int       `json:"isError"`
	IsPriceMismatch        int       `json:"isPriceMismatch"`
	IsCancelpolicyMismatch int       `json:"isCancelpolicyMismatch"`
	DifferType             string    `json:"differType"`
	DifferValue            float32   `json:"differValue"`
}

func (m *SupplierBooking) TableName() string {
	return "supplierbookings"
}
