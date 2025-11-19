package model

import (
	"roomres/bokun"
)

const MULTITOUR_ROUND_AMOUNT = 10

type MultiTourDetailRequest struct {
	From string `json:"from"`
	To   string `json:"to"`

	ActivityId int `json:"activityId"`

	Participants      int   `json:"participants"`
	ParticipantsByAge []int `json:"participantsByAge,omitempty"`
	// Paxes      []*PaxRequest `json:"paxes"`
}

type MultitourDetailResponse struct {
	Result *MultitourDetail `json:"result"`
	Error  interface{}      `json:"errors"`
}

type MultiTourPriceRequest struct {
	From       string `json:"from"`
	ActivityId int    `json:"activityId"`
	RateId     int    `json:"rateId"`
	Adults     int    `json:"adults"`
	Children   int    `json:"children"`
}

type MultitourPriceResponse struct {
	Total                  float32     `json:"total"`
	AdultPrice             float32     `json:"adultPrice"`
	ChildPrice             float32     `json:"childPrice"`
	Commission             float32     `json:"commission"`
	LoyaltyPoints          float32     `json:"loyaltyPoints"`
	CancellationPolicyText string      `json:"cancellationPolicyText"`
	Error                  interface{} `json:"errors"`
	PromotionMessage       string      `json:"promotionMessage"`
}

type MultitourTopRecommendedResponse struct {
	Result []*MultitourDetail `json:"result"`
	Error  error              `json:"errors"`
}

type MultitourDetail struct {
	ActivityDetail *bokun.ActivityDto          `json:"activityDetail"`
	Availabilities []*bokun.Availability       `json:"availabilities"`
	PickupPlaces   *bokun.ActivityPlacesDto    `json:"pickupPlaces"`
	PriceList      *bokun.ActivityPriceListDto `json:"priceList"`

	GstInfo                *GstResponse      `json:"gstInfo,omitempty"`
	LoyaltyInfo            *LoyaltyHotelInfo `json:"loyaltyInfo,omitempty"`
	CancellationPolicyText string            `json:"cancellationPolicyText"`

	Index int `json:"index,omitempty"`
}

type MultiTourBookingRequest struct {
	AgencyId          int           `json:"agencyId"`
	UserId            int           `json:"userId"`
	BookingGroupCode  string        `json:"bookingGroupCode"`
	GuestTotalPrice   float32       `json:"guestTotalPrice"`
	HotelExternalCode string        `json:"hotelExternalCode"`
	ItineraryId       int           `json:"itineraryId"`
	ItineraryCode     string        `json:"itineraryCode"`
	Currency          string        `json:"currency"`
	Total             float32       `json:"total"`
	UseTemplate       bool          `json:"useTemplate"`
	From              string        `json:"from"`
	To                string        `json:"to"`
	ActivityId        int           `json:"activityId"`
	Paxes             []*PaxRequest `json:"paxes"`

	CheckoutRequest *bokun.CheckoutRequest `json:"checkoutRequest"`
}

type MultiTourPrepareBookingResult struct {
	CartId string      `json:"cartId"`
	Error  interface{} `json:"errors"`
}

type MultiTourCartDetailRequest struct {
	CartId string `json:"cartId"`
}

type MultiTourCartDetail struct {
	CartDetail             *bokun.ShoppingCart `json:"cartDetail"`
	CheckoutOptions        *bokun.Checkout     `json:"checkoutOptions"`
	Meta                   *Meta               `json:"meta"`
	CancelDeadline         string              `json:"cancelDeadline"`
	CancellationPolicyText string              `json:"cancellationPolicyText"`
	Error                  interface{}         `json:"errors"`
}

type MultiTourSettings struct {
	DefaultSettings *MultiTourDefaultValues `json:"defaultValues"`
}

type MultiTourDefaultValues struct {
	FirstName      string `json:"firstName"`
	LastName       string `json:"lastName"`
	Gender         string `json:"gender"`
	Email          string `json:"email"`
	Nationality    string `json:"nationality"`
	DateOfBirth    string `json:"dateOfBirth"`
	PassportId     string `json:"passportId"`
	PassportExpiry string `json:"passportExpiry"`
	Organization   string `json:"organization"`
	Language       string `json:"language"`
}

type MultiTourCity struct {
	ID            int    `json:"id"`
	DestinationID int    `json:"destinationId"`
	Title         string `json:"title"`
	Code          string `json:"code"`
}

type MultiTourDestination struct {
	ID             int    `json:"id"`
	Title          string `json:"title"`
	Code           string `json:"code"`
	AvailableCount int    `json:"availableCount"`
	RegionId       int    `json:"regionId"`
}

type MultiTourRegion struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	SortIndex int    `json:"sortIndex"`
}

type MultiTourDestinationResponse struct {
	Destinations []*MultiTourDestination `json:"destinations"`
	Regions      []*MultiTourRegion      `json:"regions"`
	Cities       []*MultiTourCity        `json:"cities"`
}
