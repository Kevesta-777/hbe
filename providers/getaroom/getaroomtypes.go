package getaroom

import (
	"encoding/xml"
	roomresutils "roomres/utils"
)

type SearchRequest struct {
	CheckIn          string
	CheckOut         string
	Currency         string
	Language         string
	CountryCode      string
	Occupancy        string
	PropertyIds      []string
	SalesChannel     string
	SalesEnvironment string
	SortType         string
	Filter           string
	RatePlanCount    int
	RateOption       string
	BillingTerms     string
	PaymentTerms     string
	PartnerPos       string
	PlatformName     string
	Token            string
	RoomId           string
}

const (
	GetARoomProviderId int = 21
)

type SearchResponse struct {
	Hotels []*Hotel
}

type BookingRequest struct {
	Version   string     `json:"version"`
	Itinerary *Itinerary `json:"itinerary"`
}

type BookingResponse struct {
	Email               string                `json:"email"`
	BookingReservations []*BookingReservation `json:"reservations"`
}

type BookingCancelResponse struct {
	BookingCancelled bool `json:"booking_cancelled"`
}

func (m *SearchRequest) Clone() *SearchRequest {
	var searchRequest *SearchRequest
	roomresutils.Clone(m, &searchRequest)
	return searchRequest
}

type Reservation struct {
	Rooms          []*BookingRoom `json:"rooms"`
	AffiliateToken string         `json:"affiliate_token"`
	Tax            string         `json:"tax"`
	Fees           string         `json:"fees"`
	SubTotal       string         `json:"subtotal"`
	Total          string         `json:"total"`
	CheckIn        string         `json:"check_in"`
	CheckOut       string         `json:"check_out"`
	PropertyUuid   string         `json:"property_uuid"`
	RoomTypeUuid   string         `json:"room_type_uuid"`
	RatePlanCode   string         `json:"rate_plan_code"`
	Email          string         `json:"email"`
	Currency       string         `json:"currency"`
}

type BillingAddress struct {
	Region        string `json:"region"`
	CountryName   string `json:"country_name"`
	PostalCode    string `json:"postal_code"`
	StreetAddress string `json:"street_address"`
	Locality      string `json:"locality"`
}

type CardholderName struct {
	GivenName  string `json:"given_name"`
	FamilyName string `json:"family_name"`
}

type CreditCard struct {
	Brand                        string          `json:"brand"`
	BillingPhone                 string          `json:"billing_phone"`
	CreditCardVerificationNumber string          `json:"credit_card_verification_number"`
	Expiration                   *Expiration     `json:"expiration"`
	CreditCardAmountNumber       string          `json:"credit_card_account_number"`
	BillingAddress               *BillingAddress `json:"billing_address"`
	CardholderName               *CardholderName `json:"cardholder_name"`
}

type Expiration struct {
	Month string `json:"month"`
	Year  string `json:"year"`
}

// type Payment struct {
// 	CreditCard *CreditCard `json:"credit_card"`
// }

type Payment struct {
	GuaranteeCode string `json:"guarantee_code"`
}

type BookingRoom struct {
	GivenName  string `json:"given_name"`
	FamilyName string `json:"family_name"`
	GuestAges  []int  `json:"guest_ages"`
}

type Itinerary struct {
	AffiliateSessionCode      string            `json:"affiliate_session_code"`
	AffiliateCustomerCode     string            `json:"affiliate_customer_code"`
	AffiliateAgentCode        string            `json:"affiliate_agent_code"`
	PointOfSale               string            `json:"point_of_sale"`
	CustomerIpAddress         string            `json:"customer_ip_address"`
	CustomerUserAgent         string            `json:"customer_user_agent"`
	CustomerAcceptLanguage    string            `json:"customer_accept_language"`
	CustomerDeviceFingerprint string            `json:"customer_device_fingerprint"`
	CustomerTimezoneOffset    string            `json:"customer_timezone_offset"`
	Reservations              []*Reservation    `json:"reservations"`
	Payment                   *Payment          `json:"payment"`
	CustomFields              map[string]string `json:"custom_fields"`
}

type Phone struct {
	CountryCode string `json:"country_code"`
	AreaCode    string `json:"area_code"`
	PhoneNumber string `json:"number"`
}
type Address struct {
	Line1             string `json:"line_1"`
	Line2             string `json:"line_2"`
	Line3             string `json:"line_3"`
	City              string `json:"city"`
	StateProvinceCode string `json:"state_province_code"`
	PostalCode        string `json:"postal_code "`
	CountryCode       string `json:"country_code"`
}

type BillingContact struct {
	GivenName  string   `json:"given_name"`
	FamilyName string   `json:"family_name"`
	Email      string   `json:"email"`
	Phone      *Phone   `json:"phone"`
	Address    *Address `json:"address"`
}

type Hotel struct {
	PropertyId          string      `json:"property_id"`
	HotelScore          int64       `json:"score"`
	CheckInInstructions string      `json:"check_in_instructions"`
	SpecialInstructions string      `json:"special_instructions"`
	RoomStays           []*RoomStay `json:"roomStays"`
}

type BookingReservation struct {
	ReservationToken    string `json:"getaroom_reservation_token"`
	ConfirmationCode    string `json:"getaroom_confirmation_code"`
	CancellationPolicy  string `json:"cancellation_policy"`
	CheckInInstructions string `json:"check_in_instructions"`
}

type Room struct {
	PropertyId string `xml:"hotel-id"`
	RoomId     string `xml:"room-id"`
	Name       string `xml:"title"`
}

type RoomStay struct {
	Room                 *Room           `xml:"room"`
	BookingPricing       *BookingPricing `xml:"booking-pricing"`
	RateToken            string          `xml:"rate-token"`
	RatePlanType         string          `xml:"rate-plan-type"`
	RatePlanCode         string          `xml:"rate-plan-code"`
	CancellationPolicy   string          `xml:"cancellation-policy"`
	CancellationDeadline string          `xml:"cancellation-deadline"`
	Refundable           bool            `xml:"refundable"`

	ValueAdds []*ValueAdd `xml:"value-adds>value-add"`

	CancellationPenalties []*CancellationPenalty `xml:"cancellation-penalties>cancellation-penalty"`

	FeesCollectedAtProperty []*Fee `xml:"fees-collected-at-property>fee"`
}

type ValueAdd struct {
	Code string `xml:"code"`
	Name string `xml:"name"`
}

type Fee struct {
	Name     string  `xml:"name"`
	Total    float32 `xml:"total"`
	Currency string  `xml:"currency"`
}

type RoomReference struct {
	RoomId       string
	RatePlanCode string
	Fee          float32
	Tax          float32
	SubTotal     float32
	Total        float32
}

type CancellationPenalty struct {
	Deadline string `xml:"deadline"`
	Amount   string `xml:"amount"`
	Currency string `xml:"currency"`
	Basis    *Basis `xml:"basis"`
}

type Basis struct {
	Nights  int     `xml:"nights"`
	Amount  float32 `xml:"amount"`
	Percent float32 `xml:"percent"`
}

type NightlyRate struct {
	// XMLName   xml.Name `xml:"nightly-rates>>nightly-rate"`
	// NightlyRate	 float32 `xml:"nightly-rate"`
	Rate float32 `xml:"rate"`
	Date string  `xml:"date"`
}

type BookingPricing struct {
	XMLName      xml.Name       `xml:"booking-pricing"`
	SubTotal     float32        `xml:"subtotal"`
	Total        float32        `xml:"total"`
	Taxes        float32        `xml:"taxes"`
	Fees         float32        `xml:"fees"`
	NightlyRates []*NightlyRate `xml:"nightly-rates>nightly-rate"`
}

type Request struct {
	CheckIn string `xml:"check-in"`
}
type BoolIfElementPresent struct {
	bool
}
type Status struct {
	Success *struct{} `xml:"success"`
	Failure *struct{} `xml:"failure"`
}

type AvailabilityResponse struct {
	XMLName   xml.Name    `xml:"room-stays"`
	RoomStays []*RoomStay `xml:"room-stay"`
	Request   *Request    `xml:"request"`
	Status    *Status     `xml:"status"`
}

type Rate struct {
	Id                  string `json:"id"`
	AvailableRooms      int    `json:"available_rooms"`
	Refundable          bool   `json:"refundable"`
	FencedDeal          bool   `json:"fenced_deal"`
	FencedDealAvailable bool   `json:"fenced_deal_available"`
	DepositRequired     bool   `json:"deposit_required"`
	MerchantOfRecord    string `json:"merchant_of_record"`
}

type Name struct {
	EN string `json:"en"`
}

type LocationDescription struct {
	EN string `json:"en"`
}

type StreetAddress struct {
	EN string `json:"en"`
}

type Locality struct {
	EN string `json:"en"`
}

type Region struct {
	EN string `json:"en"`
}

type PropertyAddress struct {
	StreetAddress *StreetAddress `json:"street_address"`
	Locality      *Locality      `json:"locality"`
	Region        *Region        `json:"region"`
	PostalCode    string         `json:"postal_code"`
	CountryCode   string         `json:"country_code"`
	Latitude      float32        `json:"latitude"`
	Longitude     float32        `json:"longitude"`
}

type Brand struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Chain struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Amenity struct {
	Id   string `json:"id"`
	Name *Name  `json:"name"`
}

type RoomType struct {
	Id          string       `json:"id"`
	Name        *Name        `json:"name"`
	Description *Description `json:"description"`
}

type Description struct {
	EN string `json:"en"`
}

type Property struct {
	Id                  string               `json:"id"`
	MergedIds           []string             `json:"merged_ids"`
	CurrencyCode        string               `json:"currency_code"`
	TimeZone            string               `json:"time_zone"`
	StarRating          float32              `json:"star_rating"`
	PhoneNumber         string               `json:"phone_number"`
	ContentUpdatedAt    string               `json:"content_updated_at"`
	Name                *Name                `json:"name"`
	LocationDescription *LocationDescription `json:"location_description"`
	Description         *Description         `json:"description"`
	Address             *PropertyAddress     `json:"address"`
	Amenities           []*Amenity           `json:"amenities"`
	RoomTypes           []*RoomType          `json:"room_types"`
}
