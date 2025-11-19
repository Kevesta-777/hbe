package model

import "roomres/repository"

type BookingConfirmationRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	HotelId    int     `json:"hotelId"`
	DateFrom   string  `json:"dateFrom"`
	DateTo     string  `json:"dateTo"`
	ProviderId int     `json:"provider"`
	Total      float32 `json:"total"`

	PointsToUse float32 `json:"pointsToUse"`

	RoomId       string `json:"roomId"`
	RoomRateCode string `json:"roomRateCode"`

	Rooms []*RoomRequest `json:"rooms"`

	Accept         string `json:"accept"`
	AcceptPkg      string `json:"accept_pkg"`
	SpecialRequest string `json:"specialRequest"`

	CCId       int    `json:"ccId"`
	CCType     string `json:"ccType"`
	CCNumber   string `json:"ccNumber"`
	CCName     string `json:"ccName"`
	CCExpMonth string `json:"ccExpMonth"`
	CCExpYear  string `json:"ccExpYear"`
	Cvv        string `json:"cvv"`
	Token      string `json:"stripeToken"`
}

type RoomRequest struct {
	Phone             string `json:"phone"`
	BedTypeId         string `json:"bedTypeId"`
	SmokingPreference string `json:"smokingPreference"`

	Guests []*BookingConfirmationRoomGuest `json:"guests"`
}

type BookingConfirmationRoomGuest struct {
	FirstName          string `json:"firstName"`
	LastName           string `json:"lastName"`
	ResidencyCountry   string `json:"country_residence_code"`
	NationalityCountry string `json:"country_nationality_code"`

	Type string `json:"type"`
	Age  int    `json:"age"`

	Title string `json:"title"`
}

type BookingConfirmationResponse struct {
	BookingId        int    `json:"id"`
	ProviderId       int    `json:"provider_id"`
	BookingRef       string `json:"booking_ref"`
	BookingGroupCode string `json:"booking_group_code"`
	PaymentRef       string `json:"payment_ref"`
	StatusDisplay    string `json:"status_display"`

	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
	Nights   int    `json:"nights"`
	Email    string `json:"email"`

	Total                 float32 `json:"total"`
	SurchargeTotal        float32 `json:"surcharge_total"`
	PricePerNight         float32 `json:"price_per_night"`
	PricePerNightAllRooms float32 `json:"price_per_night_all_rooms"`
	CommissionPayout      float32 `json:"commission_payout"`

	HotelNotes     string `json:"hotel_notes"`
	CancelPolicies string `json:"CancelPolicies"`
	ProviderInfo   string `json:"providerIndo"`

	IsAU       bool `json:"is_au"`
	IsAUNonGst bool `json:"is_au_non_gst"`

	PaymentType      string                   `json:"payment_type"`
	SpecialRequest   string                   `json:"special_request"`
	PaidByPoints     float32                  `json:"paid_by_points"`
	PointsEarned     float32                  `json:"points_earned"`
	CreatedAt        string                   `json:"created_at"`
	CompanyInfo      string                   `json:"company_info"`
	FreeCancellation string                   `json:"free_cancellation"`
	Hotel            *HotelSimpleInfo         `json:"hotel"`
	Customer         *BookingCustomer         `json:"customer"`
	Room             *BookingConfirmationRoom `json:"room"`
	AgentBookingFee  float32                  `json:"agentBookingFee"`
	Rooms            []*RoomRequest           `json:"rooms"`

	ProfileCurrency string                         `json:"profile_currency"`
	GstInfo         *GstResponse                   `json:"gst_info"`
	Surcharges      []*repository.BookingSurcharge `json:"surcharges"`
	HotelFees       []*repository.BookingSurcharge `json:"hotelFees"`
}

type HotelSimpleInfo struct {
	Name       string `json:"name"`
	Address    string `json:"address"`
	StarRating int    `json:"star_rating"`
}
type BookingCustomer struct {
	Fullname  string `json:"fullname"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

type BookingConfirmationRoom struct {
	Name              string `json:"name"`
	NonRefundable     bool   `json:"non_refundable"`
	IncludesBreakfast bool   `json:"includes_breakfast"`
	Promo             bool   `json:"promo"`
}
