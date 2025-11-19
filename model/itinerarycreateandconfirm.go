package model

import "roomres/repository"

type ItineraryCreateAndConfirmRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ExpiredBookingId int `json:"expiredBookingId"`

	Itinerary      *repository.Itinerary      `json:"itinerary"`
	BookingRequest *repository.BookingRequest `json:"bookingRequest"`

	PaymentMethodId      int     `json:"ccId"`
	Token                string  `json:"stripeToken"`
	PaymentType          string  `json:"paymentType"`
	PaymentIntentId      string  `json:"paymentIntentId"` //only available if it is paymentIntent and it has been confirmed
	AcceptEnett          string  `json:"acceptEnett"`
	PointsToUse          float32 `json:"pointsToUse"`
	TopRoomCategoryIndex int     `json:"topRoomCategoryIndex"`

	ActionId string `json:"actId"`
}
