package model

import (
	"roomres/model/carrental"
	"roomres/repository"
	"time"
)

type ItineraryConfirmation struct {
	Status                 string                    `json:"status"`
	SystemStatus           int                       `json:"systemStatus"`
	Id                     int                       `json:"id"`
	ItineraryCode          string                    `json:"itineraryCode"`
	IsAu                   bool                      `json:"isAu"`
	Bookings               []*BookingConfirmation    `json:"-"`
	Transfers              []*TransferConfirmation   `json:"-"`
	Attractions            []*AttractionConfirmation `json:"-"`
	CarRentals             []*CarRentalConfirmation  `json:"-"`
	MultiTours             []*MultiTourConfirmation  `json:"-"`
	AllBookings            []interface{}             `json:"allBookings,omitempty"`
	ErrorMessage           string                    `json:"errorMessage"`
	CompanyInfo            string                    `json:"companyInfo"`
	DeferPaymentDate       string                    `json:"deferPaymentDate"`
	AgencyName             string                    `json:"agencyName"`
	PayByDate              string                    `json:"payByDate"`
	RequestedPaymentMethod string                    `json:"requestedPaymentMethod"`
	ProfileId              int                       `json:"profileId"`
}

func (m *ItineraryConfirmation) SortBookings() {

	allBookings := []interface{}{}

	for _, v := range m.Bookings {
		allBookings = append(allBookings, repository.IBookingSortValue(v))
	}

	for _, v := range m.Transfers {
		allBookings = append(allBookings, repository.IBookingSortValue(v))
	}

	for _, v := range m.Attractions {
		allBookings = append(allBookings, repository.IBookingSortValue(v))
	}

	for _, v := range m.CarRentals {
		allBookings = append(allBookings, repository.IBookingSortValue(v))
	}

	for _, v := range m.MultiTours {
		allBookings = append(allBookings, repository.IBookingSortValue(v))
	}

	m.AllBookings = repository.SortAllBookings(allBookings)
}

type BookingConfirmation struct {
	IsAu       bool `json:"isAu"`
	IsAuNonGst bool `json:"isAuNonGst"`

	ProductTypeId int `json:"productTypeId"`

	CheckInDate time.Time `json:"-"`

	Status                string  `json:"status"`
	BookingId             int     `json:"id"`
	CheckIn               string  `json:"checkIn"`
	CheckOut              string  `json:"checkOut"`
	Nights                int     `json:"nights"`
	HotelName             string  `json:"hotelName"`
	HotelAddress          string  `json:"hotelAddress"`
	ProviderId            int     `json:"providerId"`
	CommissionPayout      float32 `json:"commissionPayout"`
	Total                 float32 `json:"total"`
	PricePerNightAllRooms float32 `json:"pricePerNightAllRooms"`
	ProfileCurrency       string  `json:"profileCurrency"`
	RoomName              string  `json:"roomName"`
	PaymentType           string  `json:"paymentType"`
	FullName              string  `json:"fullName"`
	BookingGroupCode      string  `json:"bookingGroupCode"`
	BookingRef            string  `json:"bookingRef"`
	SpecialRequest        string  `json:"specialRequest"`
	CancelPolicies        string  `json:"cancelPolicies"`
	FreeCancellation      string  `json:"freeCancellation"`
	NonRefundable         bool    `json:"nonRefundable"`
	HotelNotes            string  `json:"hotelNotes"`
	ProviderInfo          string  `json:"providerInfo"`
	IsOnCredit            bool    `json:"isOnCredit"`
	AgentBookingFee       float32 `json:"agentBookingFee"`
	PointsEarned          float32 `json:"pointsEarned"`
	PaidByPoints          float32 `json:"paidByPoints"`

	Surcharges []*repository.BookingSurcharge `json:"surcharges,omitempty"`
	HotelFees  []*repository.BookingSurcharge `json:"hotelFees,omitempty"`

	Rooms []*repository.BookingRoom `json:"rooms"`

	DisplayGstMessage bool   `json:"displayGstMessage"`
	GstMessage        string `json:"gstMessage"`

	PayAtHotel            bool    `json:"payAtHotel"`
	BillableCurrency      string  `json:"billableCurrency"`
	BillablePayNow        float32 `json:"billablePayNow"`
	BillablePayAtProperty float32 `json:"billablePayAtProperty"`
	BillablePriceMessage  string  `json:"billablePriceMessage"`
}

func (m *BookingConfirmation) GetStartDate() time.Time {
	return m.CheckInDate
}

type TransferConfirmation struct {
	IsAu       bool `json:"isAu"`
	IsAuNonGst bool `json:"isAuNonGst"`

	ProductTypeId int `json:"productTypeId"`

	PickupDate        time.Time `json:"-"`
	AgentBookingFee   float32   `json:"agentBookingFee"`
	Status            string    `json:"status"`
	TransferBookingId int       `json:"id"`
	PickUpTime        string    `json:"pickUpTime"`

	TransferTime string `json:"transferTime"`

	PickUpLocation  string `json:"pickUpLocation"`
	DropOffLocation string `json:"propOffLocation"`

	Total           float32 `json:"total"`
	ProfileCurrency string  `json:"profileCurrency"`

	PointsEarned float32 `json:"pointsEarned"`
	PaidByPoints float32 `json:"paidByPoints"`

	CustomerName        string `json:"customerName"`
	CustomerEmail       string `json:"customerEmail"`
	CustomerPhoneNumber string `json:"customerPhoneNumber"`
	Passengers          int    `json:"passengers"`
	ProductType         string `json:"productType"`

	CancelPolicy string `json:"cancelpolicy"`

	DisplayGstMessage bool   `json:"displayGstMessage"`
	GstMessage        string `json:"gstMessage"`
}

func (m *TransferConfirmation) GetStartDate() time.Time {
	return m.PickupDate.AddDate(0, 0, -1)
}

type AttractionConfirmation struct {
	IsAu       bool `json:"isAu"`
	IsAuNonGst bool `json:"isAuNonGst"`

	ProductTypeId int `json:"productTypeId"`

	CheckInDate time.Time `json:"-"`

	Status           string  `json:"status"`
	BookingId        int     `json:"id"`
	CheckIn          string  `json:"checkIn"`
	CheckOut         string  `json:"checkOut"`
	Nights           int     `json:"nights"`
	ProviderId       int     `json:"providerId"`
	CommissionPayout float32 `json:"commissionPayout"`
	Total            float32 `json:"total"`
	ProfileCurrency  string  `json:"profileCurrency"`
	PaymentType      string  `json:"paymentType"`
	FullName         string  `json:"fullName"`
	BookingGroupCode string  `json:"bookingGroupCode"`
	BookingRef       string  `json:"bookingRef"`
	SpecialRequest   string  `json:"specialRequest"`
	CancelPolicies   string  `json:"cancelPolicies"`
	FreeCancellation string  `json:"freeCancellation"`
	NonRefundable    bool    `json:"nonRefundable"`
	ProviderInfo     string  `json:"providerInfo"`

	AgentBookingFee float32 `json:"agentBookingFee"`

	PointsEarned float32 `json:"pointsEarned"`
	PaidByPoints float32 `json:"paidByPoints"`

	DisplayGstMessage bool   `json:"displayGstMessage"`
	GstMessage        string `json:"gstMessage"`

	AttractionName         string `json:"attractionName"`
	AttractionModalityName string `json:"attractionModalityName"`
	AttractionAddress      string `json:"attractionAddress"`
	Phone                  string `json:"phone"`

	PaxDistribution string                       `json:"paxDistribution"`
	Comments        string                       `json:"comments"`
	Questions       []*AttractionDetailsQuestion `json:"questions"`
}

type CarRentalConfirmation struct {
	IsAu       bool `json:"isAu"`
	IsAuNonGst bool `json:"isAuNonGst"`

	ProductTypeId int `json:"productTypeId"`

	CheckInDate time.Time `json:"-"`

	Status           string  `json:"status"`
	BookingId        int     `json:"id"`
	CheckIn          string  `json:"checkIn"`
	CheckOut         string  `json:"checkOut"`
	Nights           int     `json:"nights"`
	ProviderId       int     `json:"providerId"`
	CommissionPayout float32 `json:"commissionPayout"`
	Total            float32 `json:"total"`
	ProfileCurrency  string  `json:"profileCurrency"`
	PaymentType      string  `json:"paymentType"`
	FullName         string  `json:"fullName"`
	Email            string  `json:"email"`
	BookingGroupCode string  `json:"bookingGroupCode"`
	BookingRef       string  `json:"bookingRef"`
	SpecialRequest   string  `json:"specialRequest"`
	CancelPolicies   string  `json:"cancelPolicies"`
	FreeCancellation string  `json:"freeCancellation"`
	NonRefundable    bool    `json:"nonRefundable"`
	ProviderInfo     string  `json:"providerInfo"`

	AgentBookingFee float32 `json:"agentBookingFee"`

	PointsEarned float32 `json:"pointsEarned"`
	PaidByPoints float32 `json:"paidByPoints"`

	DisplayGstMessage bool   `json:"displayGstMessage"`
	GstMessage        string `json:"gstMessage"`

	VehicleName  string `json:"vehicleName"`
	VehicleCode  string `json:"vehicleCode"`
	PickupTime   string `json:"pickupTime"`
	DropoffTime  string `json:"dropoffTime"`
	FromLocation string `json:"fromLocation"`
	ToLocation   string `json:"toLocation"`
	Phone        string `json:"phone"`

	IsHertz               bool   `json:"isHertz"`
	IsAvis                bool   `json:"isAvis"`
	IsKeyInGo             bool   `json:"iskeyInGo"`
	RentalDays            int    `json:"rentalDays"`
	AccountingInformation string `json:"accountingInformation"`
	IATA                  string `json:"iata"`
	RateCode              string `json:"rateCode"`
	PreRegistrationUrl    string `json:"preRegistrationUrl"`

	RateDetail     *carrental.VehRateRuleRS `json:"rateDetail"`
	BookingRequest *CarRentalBookingRequest `json:"bookingRequest"`

	PaxDistribution string `json:"paxDistribution"`
	Comments        string `json:"comments"`
}

type MultiTourConfirmation struct {
	IsAu       bool `json:"isAu"`
	IsAuNonGst bool `json:"isAuNonGst"`

	ProductTypeId int `json:"productTypeId"`

	CheckInDate time.Time `json:"-"`

	Status           string  `json:"status"`
	BookingId        int     `json:"id"`
	CheckIn          string  `json:"checkIn"`
	CheckOut         string  `json:"checkOut"`
	Nights           int     `json:"nights"`
	ProviderId       int     `json:"providerId"`
	CommissionPayout float32 `json:"commissionPayout"`
	Total            float32 `json:"total"`
	DepositTotal     float32 `json:"depositTotal"`
	ProfileCurrency  string  `json:"profileCurrency"`
	PaymentType      string  `json:"paymentType"`
	FullName         string  `json:"fullName"`
	BookingGroupCode string  `json:"bookingGroupCode"`
	BookingRef       string  `json:"bookingRef"`
	SpecialRequest   string  `json:"specialRequest"`
	CancelPolicies   string  `json:"cancelPolicies"`
	CancelDeadLine   string  `json:"cancelDeadline"` //for multitour deposit taken cancellation
	FreeCancellation string  `json:"freeCancellation"`
	NonRefundable    bool    `json:"nonRefundable"`
	ProviderInfo     string  `json:"providerInfo"`

	AgentBookingFee float32 `json:"agentBookingFee"`

	PointsEarned float32 `json:"pointsEarned"`
	PaidByPoints float32 `json:"paidByPoints"`

	DisplayGstMessage bool   `json:"displayGstMessage"`
	GstMessage        string `json:"gstMessage"`

	ActivityName string `json:"activityName"`
	Phone        string `json:"phone"`

	PaxDistribution string `json:"paxDistribution"`
	Comments        string `json:"comments"`
}

func (m *AttractionConfirmation) GetStartDate() time.Time {
	return m.CheckInDate
}

func (m *CarRentalConfirmation) GetStartDate() time.Time {
	return m.CheckInDate
}

func (m *MultiTourConfirmation) GetStartDate() time.Time {
	return m.CheckInDate
}
