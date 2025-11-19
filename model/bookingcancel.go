package model

import (
	"database/sql"
	"roomres/utils"
	"time"
)

type CancelResultBooking struct {
	BookingId         int
	AgencyId          int
	UserId            int
	HotelId           int
	HotelExternalCode string
	Status            int
	//ItineraryStatus int `gorm:"column:booking_itinerary_status"`

	Email        string
	CustomerName string

	ProviderId int

	BookingGroupCode   string
	ProviderBookingRef string
	RoomType           string
	CheckIn            time.Time
	CheckOut           time.Time

	CheckInFormat   string
	CheckOutFormat  string
	CheckInDisplay  string
	CheckOutDisplay string
	RatePerNight    float32
	Nights          int

	NumOfRoomsDisplay  int
	NumOfGuestsDisplay int

	IsConfirmedDisplay bool

	Details string

	Total            float32
	ProviderTotal    float32
	GuestTotalPrice  float32
	Commission       float32
	CommissionPayout float32
	CommissionRr     float32

	PaidByPoints float32

	ProfileId       int
	ProfileCurrency string

	AffiliateProfileId int
	ItineraryId        int

	SpecialRequest string

	PaymentRef  string
	CcId        int
	PaidAt      utils.NullTime
	PaymentType string
	CcProvider  string

	SupplierName string
	SupplierRef  string

	CancelledAt       utils.NullTime
	CancelRequestedAt utils.NullTime
	CancelReasonIndex int
	CancelData        string
	CancelRef         string

	CreatedAt time.Time
	UpdatedAt time.Time

	HotelPhoneNumber string

	//LoyaltyEarningId sql.NullInt64 `gorm:"column:loyalty_earning_id"  json:"-"`

	PointsEarned float32

	LoyaltyScopeJson string

	ProductTypeId int

	GstType  int
	GstValue float32

	OriginalBookingId sql.NullInt64

	DisplayGstMessage bool
	GstMessage        string
}
