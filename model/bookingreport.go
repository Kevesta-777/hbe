package model

import "time"

type BookingReportRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	SearchText string `json:"search"`
	Status     string `json:"status"`

	RateTypeId string `json:"rateType"`

	FilterBy string `json:"filterBy"`

	DateFrom string `json:"dateFrom"`
	DateTo   string `json:"dateTo"`

	PayStatus string `json:"payStatus"`
}

type BookingReportResponse struct {
	Items []*BookingReportItem `json:"reservations"`

	//id
	//booking_group_code
	//booking_ref
	//customer.fullname
	//.hotel.name
	//item.id, item.hotel.address, item.room.name, item.rooms, item.room.includes_breakfast
	//check_in
	//nights
	//total
	//commission_payout
	//provider_id
	//{item.agent.firstname} {item.agent.lastname}
	//created_at
	//cancel_policies
	//special_request
	//status_display
}

type BookingReportItem struct {
	Id               int    `json:"id"`
	ItineraryId      int    `json:"itineraryId"`
	BookingGroupCode string `json:"booking_group_code"`
	BookingRef       string `json:"booking_ref"`

	Customer *Customer `json:"customer"`
	Hotel    *Hotel    `json:"hotel"`
	Room     *Room     `json:"room"`
	Rooms    []*Room   `json:"rooms"`

	CheckIn     string    `json:"check_in"`
	CheckInTime time.Time `json:"-"`

	PaymentDate     string    `json:"payment_date"`
	PaymentDateTime time.Time `json:"-"`

	ProfileId              int    `json:"profileId"`
	RequestedPaymentMethod string `json:"requestedPaymentMethod"`
	PayByDate              string `json:"payByDate"`

	PaymentPending bool `json:"payment_pending"`

	Nights            int                `json:"nights"`
	Total             float32            `json:"total"`
	CommissionPayout  float32            `json:"commission_payout"`
	ProviderId        int                `json:"provider_id"`
	BookingReportUser *BookingReportUser `json:"agent"`

	CreatedAt     string    `json:"created_at"`
	CreatedAtTime time.Time `json:"-"`

	CancelPolicies string `json:"cancel_policies"`
	SpecialRequest string `json:"special_request"`

	StatusDisplay   string `json:"status_display"`
	Status          int    `json:"status"`
	ItineraryStatus int    `json:"itinerary_status"`

	ProductTypeId int `json:"product_type_id"`

	PaymentType string `json:"-"`
	PaymentRef  string `json:"-"`

	TransferInfo   *TransferInfo   `json:"transferInfo"`
	AttractionInfo *AttractionInfo `json:"attractionInfo"`
	CarRentalInfo  *CarRentalInfo  `json:"carRentalInfo"`
	MultiTourInfo  *MultiTourInfo  `json:"multiTourInfo"`
}

type BookingReportUser struct {
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

type Customer struct {
	FillName string `json:"fullname"`
}

type Hotel struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Room struct {
	Name              string `json:"name"`
	IncludesBreakfast bool   `json:"includes_breakfast"`

	Guests []*Guest `json:"guests"`
}

type Guest struct {
}

type TransferInfo struct {
	PickupOneway       string          `json:"pickupOneway"`
	NoAdults           int             `json:"noadults"`
	NoChildren         int             `json:"nochildren"`
	NoInfants          int             `json:"noinfants"`
	NoPax              int             `json:"nopax"`
	FromDetails        *LocationDetail `json:"fromdetails,omitempty"`
	ToDetails          *LocationDetail `json:"todetails,omitempty"`
	CancellationPolicy string          `json:"cancellation_policy"`
}

type AttractionInfo struct {
	Name string `json:"name"`
}

type CarRentalInfo struct {
	Name string `json:"name"`
}

type MultiTourInfo struct {
	Name string `json:"name"`
}

type BookingReportDownloadResponse struct {
	Body []byte
}
