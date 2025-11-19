package hotelprovidercontent

type WebsiteHotelContent struct {
	PropertyId  string        `json:"propertyId"`
	Name        string        `json:"name"`
	Phone       string        `json:"phone"`
	StarRating  float64       `json:"starRating"`
	GuestRating *GuestRating  `json:"guestRating"`
	Address     *Address      `json:"address"`
	Lat         float64       `json:"lat"`
	Lon         float64       `json:"lon"`
	Images      []*HotelImage `json:"images"`
	Amenities   []*Amenity    `json:"amenities"`
}

type Address struct {
	City        string `json:"city"`
	Country     string `json:"country"`
	State       string `json:"state"`
	FullAddress string `json:"fullAddress"`
	Line1       string `json:"line1"`
	Line2       string `json:"line2"`
	PostalCode  string `json:"postalCode"`
}

type HotelImage struct {
	Primary      bool   `json:"primary"`
	Caption      string `json:"caption"`
	SearchUrl    string `json:"searchUrl"`
	DetailUrl    string `json:"detailUrl"`
	ThumbnailUrl string `json:"thumbnailUrl"`
}

type GuestRating struct {
	Count                 int                `json:"count"`
	RecommendationPercent float64            `json:"recommendationPercent"`
	OverallRating         float64            `json:"overallRating"`
	Items                 []*GuestRatingItem `json:"items"`
}

type GuestRatingItem struct {
	Name          string  `json:"name"`
	Rating        float64 `json:"rating"`
	RatingPresent bool    `json:"ratingPresent"`
}
