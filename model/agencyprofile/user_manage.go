package agencyprofile

type UserSearchRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	Query        string `json:"q"`
	Status       int    `json:"status"`
	IncludeSales bool   `json:"includeSales"`
}

type UserSearchResponse struct {
	Users []*User `json:"agents"`
}

type User struct {
	Id                  int     `json:"id"`
	FirstName           string  `json:"firstname"`
	LastName            string  `json:"lastname"`
	Status              int     `json:"status"`
	StatusDisplay       string  `json:"statusDisplay"`
	BookingTotalRevenue float32 `json:"booking_total_revenue"`
	NumBookings         int     `json:"num_bookings"`
	ActivatedAt         string  `json:"activated,omitempty"`
	Phone               string  `json:"-"`
}

type UserSearchDownloadResponse struct {
	Body []byte
}

type UserActionRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ActionUserId int `json:"actionUserId"`
}

type UserActionResponse struct {
	User
}
