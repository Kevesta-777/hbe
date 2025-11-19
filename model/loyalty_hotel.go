package model

type LoyaltyHotelRequest struct {
	Context *EarningContext `json:"context"`
}

type LoyaltyHotelInfo struct {
	PointsToAmountRatio    float32 `json:"pointsToAmountRatio"`
	AvailableLoyaltyPoints float32 `json:"loyaltyPoints"`
	PendingLoyaltyPoints   float32 `json:"pendingLoyaltyPoints"`

	Items []*LoyaltyHotelInfoItem `json:"items"`
}

type LoyaltyHotelInfoItem struct {
	HotelId      int    `json:"hotelId"`
	RoomTypeCode string `json:"roomTypeCode"`

	LoyaltyPoints float32 `json:"loyaltyPoints"`

	PromotionId      int    `json:"promotionId"`
	PromotionMessage string `json:"promotionMessage"`
}
