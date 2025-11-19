package models

import "roomres/model/hotelcollection"

type SearchResponse struct {
	Body []*SearchResponseHotel  `json:"data"`
	Meta *SearchResponseMetaData `json:"meta"`
}

type SearchResponseMetaData struct {
	TotalHotels     int     `json:"totalHotels"`
	AvailableHotels int     `json:"availableHotels"`
	MaxPrice        float32 `json:"maxPrice"`
	MinPrice        float32 `json:"minPrice"`
	Recommendations bool    `json:"recommendations"`
	EanCsid         string  `json:"eancsid"`

	ActionId         string `json:"actid"`
	StrategyGroupId  int    `json:"strategyGroupId"`
	StrategyGroupIds string `json:"strategyGroupIds"`

	HotelPageUrlPart string `json:"hotelPageUrlPart"`

	ProfileCurrency string `json:"profile_currency"`
	ProfileId       int    `json:"-"`

	PriceCategories *PriceCategories `json:"priceCategories,omitempty"`
}

type SearchResponseHotel struct {
	HotelId                int     `json:"id"`
	Name                   string  `json:"name"`
	Address                string  `json:"address"`
	Address1               string  `json:"address1"`
	Address2               string  `json:"address2"`
	City                   string  `json:"city"`
	State                  string  `json:"state"`
	Country                string  `json:"country"`
	Lat                    string  `json:"lat"`
	Lon                    string  `json:"lon"`
	TripAdvisorRating      float32 `json:"tripAdvisorRating"`
	TripAdvisorReviewCount int     `json:"tripAdvisorReviewCount"`
	TripAdvisorRatingUrl   string  `json:"tripAdvisorRatingUrl"`
	NonRefundable          bool    `json:"non_refundable"`
	StarRating             float32 `json:"star_rating"`
	GuestOverallRating     string  `json:"guestOverallRating"`
	IsRecommendation       bool    `json:"isRecommendation"`
	AllPaxNamesRequired    string  `json:"all_pax_names_required"`
	ExternalRef            string  `json:"external_ref"`

	Images     []*HotelImage     `json:"images"`
	Attributes []*HotelAttribute `json:"attributes"`

	Ota        *SearchResponseHotelRate `json:"ota"`
	Net        *SearchResponseHotelRate `json:"net"`
	PayAtHotel *SearchResponseHotelRate `json:"payAtHotel"`
}

type HotelImage struct {
	ImageUrl     string `json:"url"`
	ImageFullUrl string `json:"url_full"`
	Caption      string `json:"caption"`
	Default      bool   `json:"default"`
}

type HotelAttribute struct {
	Id          int    `json:"id"`
	Type        string `json:"type"`
	SubType     string `json:"sub_type"`
	Description string `json:"description"`
}

type SearchResponseHotelRate struct {
	ProviderId            int          `json:"provider"`
	Ref                   string       `json:"id"`
	ShortRef              string       `json:"rate_code"`
	Description           string       `json:"description"`
	IncludesBreakfast     bool         `json:"includes_breakfast"`
	NonRefundable         bool         `json:"non_refundable"`
	Promo                 bool         `json:"promo"`
	MaxOccupancy          int          `json:"max_occupancy"`
	QuotedOccupancy       int          `json:"quoted_occupancy"`
	NumAvailable          int          `json:"num_available"`
	PricePerNight         float32      `json:"price_per_night"`
	PricePerNightAllRooms float32      `json:"price_per_night_all_rooms"`
	PricePerNightRate     float32      `json:"price_per_night_rate"`
	PricePerNightBase     float32      `json:"price_per_night_base"`
	SurchargeTotal        float32      `json:"surcharge_total"`
	Total                 float32      `json:"total"`
	CommissionableTotal   float32      `json:"commissionable_total"`
	Commission            float32      `json:"commission"`
	CommissionPerNight    float32      `json:"commission_per_night"`
	Nights                int          `json:"nights"`
	CancellationPolicy    string       `json:"cancellation_policy"`
	FreeCancellation      string       `json:"free_cancellation"`
	RoomNotes             string       `json:"room_notes"`
	BedTypes              []string     `json:"bed_types"`
	Surcharges            []*ExtraRate `json:"surcharges"`
	HotelFees             []*ExtraRate `json:"hotelFees"`
	LoyaltyPoints         float32      `json:"loyalty_points"`
	EarningRate           float32      `json:"earning_rate"`
	CommissionMessage     string       `json:"commission_message"`
}

type ExtraRate struct {
	Type        string  `json:"type"`
	Amount      float32 `json:"amount"`
	Description string  `json:"description"`
}

type HotelBasicInfo struct {
	HotelId            int
	StarRating         float32
	Facilities         []string
	Accessibilities    []string
	PropertyType       string
	SearchInfo         *hotelcollection.SearchInfo
	GuestOverallRating string
	CountryCode        string
}
