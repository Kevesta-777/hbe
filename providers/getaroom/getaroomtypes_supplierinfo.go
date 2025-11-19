package getaroom

type ItineraryInfo struct {
	Email        string             `json:"email"`
	Reservations []*ReservationInfo `json:"reservations"`

	CustomFields *CustomFields `json:"custom_fields"`
}

type ReservationInfo struct {
	Rooms            []*ReservationRoomInfo `json:"rooms"`
	ConfirmationCode string                 `json:"getaroom_confirmation_code"`
	CancellationCode string                 `json:"getaroom_cancellation_code"`
	ReservationToken string                 `json:"getaroom_reservation_token"`
	Tax              string                 `json:"tax"`
	Fees             string                 `json:"fees"`
	SubTotal         string                 `json:"subtotal"`
	Total            string                 `json:"total"`
	CheckIn          string                 `json:"check_in"`
	CheckOut         string                 `json:"check_out"`
	RoomTypeTitle    string                 `json:"room_type_title"`
	RoomTypeUuid     string                 `json:"room_type_uuid"`
	RatePlanCode     string                 `json:"rate_plan_code"`
	Email            string                 `json:"email"`
	Currency         string                 `json:"currency"`

	CancellationPolicy string  `json:"cancellation_policy"`
	CancellationFee    float32 `json:"cancellation_fee"`

	Status string `json:"state"`

	PropertyUuid    string                      `json:"property_uuid"`
	PropertyAddress *ReservationPropertyAddress `json:"property_address"`
	PropertyName    string                      `json:"property_name"`
}

type ReservationRoomInfo struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Ages      string `json:"ages"`
	Adults    int    `json:"adults"`
	Children  int    `json:"children"`
}

type ReservationPropertyAddress struct {
	CountryCode   string `json:"country_code"`
	PostalCode    string `json:"postal_code"`
	Region        string `json:"region"`
	Locality      string `json:"locality"`
	StreetAddress string `json:"street_address"`
}

type CustomFields struct {
	Confirmation string `json:"confirmation"`
}
