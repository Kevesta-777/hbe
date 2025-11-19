package model

import (
	"time"
)

type ItineraryVoucherForCustomerRequest struct {
	ItineraryId      int             `json:"itineraryId"`
	UserId           int             `json:"userId"`
	NewTotal         float32         `json:"newTotal"`
	ShowEachPrice    bool            `json:"showEachPrice"`
	ShowDetail       bool            `json:"showDetail"`
	ShowCancelPolicy bool            `json:"showCancelPolicy"`
	ShowTotalPrice   bool            `json:"showTotalPrice"`
	ShowAgentNotes   bool            `json:"showAgentNotes"`
	AgentNotes       string          `json:"agentNotes"`
	NewPriceList     []*NewPriceInfo `json:"newPrices"`
}

type NewPriceInfo struct {
	BookingId     int     `json:"bookingId"`
	ProductTypeId int     `json:"productTypeId"`
	BookingTotal  float32 `json:"bookingTotal"`
}

type CustomBooking struct {
	HotelDescription string
	BookingData      interface{}
}

type Itinerary struct {
	Id          int    `json:"id"`
	UserId      int    `json:"userId"`
	AgencyId    int    `json:"agencyId"`
	ProfileId   int    `json:"profileId"`
	Name        string `json:"name"`
	DetailsJson string `json:"-"`
	// ItineraryDetails  *ItineraryDetails  `json:"details"`
	Bookings          []*HotelBooking    `json:"-"`
	TransferBookings  []*TransferBooking `json:"-"`
	AllBookings       []*CustomBooking   `json:"allBookings,omitempty"`
	NumHotels         int                `json:"numHotels"`
	HotelNames        string             `json:"hotelNames"`
	PaymentRef        string
	TotalChargeAmount float32  `json:"totalChargeAmount"`
	PaymentMethods    []string `json:"paymentMethods"`
	ProfileCurrency   string   `json:"profileCurrency"`
}

// type ItineraryDetails struct {
// 	Rooms []*ItineraryRoom `json:"rooms"`
// }

// type ItineraryRoom struct {
// 	Guests []*ItineraryRoomGuest `json:"guests"`
// }

// type ItineraryRoomGuest struct {
// 	FirstName string `json:"firstName"`
// 	LastName  string `json:"lastName"`
// 	Type      string `json:"type"`
// 	Age       int    `json:"age"`
// 	Title     string `json:"title"`
// }

type HotelBooking struct {
	BookingId          int             `json:"id"`
	AgencyId           int             `json:"agency_id"`
	UserId             int             `json:"user_id"`
	HotelId            int             `json:"hotel_id"`
	Hotel              *HotelInfo      `json:"hotel"`
	Email              string          `json:"email"`
	CustomerName       string          `json:"customerName"`
	ProviderId         int             `json:"provider_id"`
	RoomType           string          `json:"room_type"`
	CheckIn            time.Time       `json:"check_in"`
	CheckOut           time.Time       `json:"check_out"`
	CheckInDisplay     string          `json:"checkInDisplay"`
	CheckOutDisplay    string          `json:"checkOutDisplay"`
	NumOfRoomsDisplay  int             `json:"numOfRooms"`
	NumOfGuestsDisplay int             `json:"numOfGuests"`
	Details            string          `json:"-"`
	BookingDetails     *BookingDetails `json:"details"`

	Total           float32 `json:"total"`
	ProviderTotal   float32 `json:"provider_total"`
	GuestTotalPrice float32 `json:"guest_total_price"`

	ProfileId       int    `json:"profile_id"`
	ProfileCurrency string `json:"profileCurrency"`

	AffiliateProfileId int    `json:"affiliate_profile_id"`
	ItineraryId        int    `json:"itinerary_id"`
	HotelPhoneNumber   string `json:"hotel_phone_number"`
	ProductTypeId      int    `json:"productTypeId"`
	HotelDescription   string `json:"hotelDescription"`
}

type HotelInfo struct {
	HotelId    int     `json:"EANHotelID"`
	StarRating float32 `json:"starRating"`
	Name       string  `json:"name"`
	Address1   string  `json:"address1"`
	Address2   string  `json:"address2"`
	City       string  `json:"city"`
	Country    string  `json:"country"`

	HotelImages []*HotelImageInfo
}

type HotelImageInfo struct {
	ImageUrl     string `gorm:"column:URL"`
	ThumbnailUrl string `gorm:"column:ThumbnailURL"`
	DefaultImage bool   `gorm:"column:DefaultImage"`
}

type BookingDetails struct {
	HotelNotes      string         `json:"hotelNotes"`
	Rooms           []*BookingRoom `json:"rooms"`
	HotelName       string         `json:"hotelName"`
	HotelAddress    string         `json:"hotelAddress"`
	Title           string         `json:"title"`
	Firstname       string         `json:"firstname"`
	Lastname        string         `json:"lastname"`
	BookingEmail    string         `json:"bookingEmail"`
	GuestTotalPrice float32        `json:"guestTotalPrice"`
	Balance         float32        `json:"balance"`
}

type BookingRoom struct {
	Phone     string `json:"phone"`
	Adults    int    `json:"adults"`
	Children  int    `json:"children"`
	BoardType string `json:"boardType"`

	Guests []*BookingRoomGuest `json:"guests"`
}

type BookingRoomGuest struct {
	Type      string `json:"type"`
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
	Age       int    `json:"age"`
	Title     string `json:"title"`
}
type TransferBooking struct {
	Id            int `json:"id"`
	AgencyId      int `json:"agency_id"`
	UserId        int `json:"user_id"`
	Status        int `json:"status"`
	HotelId       int `json:"hotel_id"`
	ProductTypeId int `json:"productTypeId"`
	//contact
	Email     string `json:"email"`
	Title     string `json:"title"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Telephone string `json:"telephone"`

	//pricing
	Currency           string    `json:"currency"`
	TotalPrice         float32   `json:"totalprice"`
	PickupOneway       time.Time `json:"pickupOneway"`
	ProfileId          int       `json:"profile_id"`
	AffiliateProfileId int       `json:"affiliate_profile_id"`
	ProfileCurrency    string    `json:"profileCurrency"`

	DetailsJson string      `json:"-"`
	Transfers   interface{} `json:"transfers"`
}
