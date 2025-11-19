package model

type DashboardRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type DashboardResponse struct {
	ItinerariesHeld       int `json:"itinerariesHeld"`
	ItinerariesQuote      int `json:"itinerariesQuote"`
	ConfirmedReservations int `json:"confirmedReservations"`

	LoyaltyInfo *LoyaltyInfoResponse `json:"loyaltyInfo"`
}
