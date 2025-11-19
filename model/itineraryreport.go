package model

import (
	"database/sql"
	"roomres/repository"
	"roomres/utils"
	"time"
)

type ItineraryReportSearch struct {
	QueryList *ItineraryReportRequest `json:"queryList"`
	Limit     int                     `json:"limit"`
	Offset    int                     `json:"offset"`
}

type ItineraryReportRequest struct {
	AgencyId   int       `json:"agencyId"`
	Status     int       `json:"status"`
	NameFilter string    `json:"nameFilter"`
	CodeFilter string    `json:"codeFilter"`
	DateFrom   time.Time `json:"dateFrom"`
	DateTo     time.Time `json:"dateTo"`
	CloneOnly  bool      `json:"cloneOnly"`
	ParentOnly bool      `json:"parentOnly"`
}

type ItineraryReport struct {
	Id int `json:"id"`

	UserId     int    `json:"userId"`
	UserName   string `json:"userName"`
	AgencyId   int    `json:"agencyId"`
	ProfileId  int    `json:"profileId"`
	AgencyName string `json:"agencyName"`

	Name string `json:"name"`
	Code string `json:"code"`

	Status int `json:"status"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	PaidAt time.Time `json:"paidAt"`
	HoldAt time.Time `json:"holdAt"`

	NumHotels  int    `json:"numHotels"`
	HotelNames string `json:"hotelNames"`

	PaymentRef        string  `json:"paymentRef"`
	TotalChargeAmount float32 `json:"totalChargeAmount"`
}

type ItineraryReportPage struct {
	Total       int                `json:"total"`
	Offset      int                `json:"offset"`
	PageSize    int                `json:"pageSize"`
	Itineraries []*ItineraryReport `json:"data"`
}

type ItineraryReportDetailRequest struct {
	Id int `json:"id"`
}

type ItineraryReportDetail struct {
	Id int `json:"id"`

	UserId    int `json:"userId"`
	AgencyId  int `json:"agencyId"`
	ProfileId int `json:"profileId"`

	UserName   string `json:"userName"`
	AgencyName string `json:"agencyName"`

	Name string `json:"name"`
	Code string `json:"code"`

	Status int `json:"status"`

	DetailsJson string `json:"-"`

	ItineraryDetails *repository.ItineraryDetails `json:"details"`

	// Bookings         []*repository.Booking         `json:"-"`
	// TransferBookings []*repository.TransferBooking `json:"-"`

	AllBookings []interface{} `json:"allBookings,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	PaidAt utils.NullTime `json:"paidAt"`
	HoldAt utils.NullTime `json:"holdAt"`

	PayDeadline string `json:"payDeadline"`

	FirstCheckIn utils.NullTime `json:"firstCheckIn"`
	LastCheckIn  utils.NullTime `json:"lastCheckIn"`

	CancellationDeadline utils.NullTime `json:"cancellationDeadLine"`

	AllowBookHold    bool   `json:"allowBookHold"`
	AllowDefer       bool   `json:"allowDefer"`
	DeferPaymentDate string `json:"deferPaymentDate"`

	NumHotels  int    `json:"numHotels"`
	HotelNames string `json:"hotelNames"`

	PaymentRef        string  `json:"paymentRef"`
	PaymentStatus     int     `json:"paymentStatus"`
	TotalChargeAmount float32 `json:"totalChargeAmount"`

	PaymentMethods  []string `json:"paymentMethods"`
	ProfileCurrency string   `json:"profileCurrency"`

	OriginalItineraryId sql.NullInt64 `json:"originalItineraryId"`

	LoyaltySpendInfo   *repository.LoyaltySpendInfo   `json:"loyaltySpendInfo"`
	LoyaltyEarningInfo *repository.LoyaltyEarningInfo `json:"loyaltyEarningInfo"`

	ParentItineraries   []*repository.ItineraryReport `json:"parentItineraries,omitempty"`
	ChildrenItineraries []*repository.ItineraryReport `json:"childrenItineraries,omitempty"`

	TemplateAccessType   int                   `json:"templateAccessType"`
	TemplateAccessDetail *TemplateAccessDetail `json:"templateAccessDetail"`

	ItineraryRange *ItineraryRange `json:"itineraryRange"`

	StripeInfoMessage string `json:"stripeInfoMessage" gorm:"-"`
}
