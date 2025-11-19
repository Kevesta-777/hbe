package model

import (
	"time"
)

type BookingUpdateResponse struct {
	ReturnCode int         `json:"returnCode"` // 1 - success
	Booking    interface{} `json:"booking"`
}

type BookingUpdateRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingId        int     `json:"bookingId"`
	BookingUserId    int     `json:"bookingUserId"`
	BookingAgencyId  int     `json:"bookingAgencyId"`
	Status           int     `json:"status"`
	ProviderId       int     `json:"providerId"`
	RoomTypeName     string  `json:"roomTypeName"`
	CustomerName     string  `json:"customerName"`
	CheckIn          string  `json:"checkIn"`
	CheckOut         string  `json:"checkOut"`
	ProviderTotal    float32 `json:"providerTotal"`
	Total            float32 `json:"total"`
	CommissionPayout float32 `json:"commissionPayout"`
	Commission       float32 `json:"commission"`
	CommissionRr     float32 `json:"commissionRr"`
	BookingRef       string  `json:"bookingRef"`
	Hcn              string  `json:"hcn"`
	HotelPhoneNumber string  `json:"hotelPhoneNumber"`

	HotelId      int    `json:"hotelId"`
	HotelName    string `json:"hotelName"`
	HotelAddress string `json:"hotelAddress"`
	BoardType    string `json:"boardType"`

	IssuePartialRefund bool `json:"issuePartialRefund"`
}

type BookingUpdateHcnSentAtRequest struct {
	AgencyId  int `json:"agencyId"`
	UserId    int `json:"userId"`
	BookingId int `json:"bookingId"`
}

type UpdatePayDateAndTypeRequest struct {
	AgencyId     int    `json:"agencyId"`
	UserId       int    `json:"userId"`
	BookingId    int    `json:"bookingId"`
	PayLaterDate string `json:"payLaterDate"`
	ItineraryId  int    `json:"itineraryId"`
	PaymentType  string `json:"paymentType"`
}

type GetPayLaterBookingsRequest struct {
	AgencyId    int `json:"agencyId"`
	UserId      int `json:"userId"`
	BookingId   int `json:"bookingId"`
	ItineraryId int `json:"itineraryId"`
}

type BookingUpdateHcnSentAtResponse struct {
	ReturnCode int       `json:"returnCode"` // 1 - success
	HcnSentAt  time.Time `json:"hcnSentAt"`
}

type ItineraryUpdateResponse struct {
	ItineraryId  int `json:"itineraryId"`
	UpdateResult int `json:"updateResult"`
}

type BookingAddNoteRequest struct {
	BookingId int    `json:"bookingId"`
	Note      string `json:"note"`
}

type BookingAddNoteResponse struct {
	ReturnCode int         `json:"returnCode"` // 1 - success
	Booking    interface{} `json:"booking"`
}

type BookingTransferUpdateResponse struct {
	ReturnCode int         `json:"returnCode"` // 1 - success
	Booking    interface{} `json:"booking"`
	Transfer   interface{} `json:"transfer"`
}

type BookingSearchForUpcomingPayment struct {
	Query  string `json:"query"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

type UpcomingPayment struct {
	Id                     int        `json:"id"`
	CheckIn                time.Time  `json:"checkIn"`
	ProviderName           string     `json:"providerName"`
	CancellationDeadline   time.Time  `json:"cancellationDeadline"`
	RequestedPaymentMethod string     `json:"requestedPaymentMethod"`
	BookingPayByDate       *time.Time `json:"bookingPayByDate"`
	ItineraryPayByDate     *time.Time `json:"itineraryPayByDate"`
	IsCritical             bool       `json:"isCritical"`
}

type BookingsForUpcomingPayment struct {
	Total               int                `json:"total"`
	Offset              int                `json:"offset"`
	PageSize            int                `json:"pageSize"`
	UpcomingPaymentList []*UpcomingPayment `json:"upcomingPaymentList"`
}

type PayLaterBooking struct {
	BookingId            int       `json:"bookingId"`
	ProviderName         string    `json:"providerName"`
	CheckIn              time.Time `json:"checkIn"`
	PayByDate            time.Time `json:"payByDate"`
	CancellationDeadLine string    `json:"cancellationDeadline"`
}

type PayLaterBookingResponse struct {
	CancellationDeadLine time.Time          `json:"cancellationDeadline"`
	PaymentMethod        string             `json:"requestedPaymentMethod"`
	PayByDate            time.Time          `json:"payByDate"`
	BookingList          []*PayLaterBooking `json:"bookingList"`
}
