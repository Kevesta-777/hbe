package rapid

import (
	"encoding/xml"
	"roomres/hbemodels/models"
	rapidmodels "roomres/hbemodels/providers/rapid"
	roomresutils "roomres/utils"
	"strings"
)

const (
	RapidOtaProviderId     int = 18
	RapidPkgProviderId     int = 19
	HotelCollectProviderId int = 23

	BookingErrorPriceMismatch        = "price_mismatch"
	BookingErrorRoomsUnavailable     = "rooms_unavailable"
	BookingErrorInvalidInput         = "invalid_input"
	BookingErrorCcDeclined           = "cc_declined"
	BookingErrorUnauthorized         = "request_unauthorized"
	BookingErrorUnauthenticated      = "request_unauthenticated"
	BookingErrorServiceAvailable     = "service_unavailable"
	BookingErrorUnknownInternalError = "unknown_internal_error"
	BookingErrorTooManyRequest       = "too_many_requests"
	BookingErrorUpgradeRequired      = "upgrade_required"

	PriceCheckStatusAvailable    = "available"
	PriceCheckStatusMatched      = "matched"
	PriceCheckStatusPriceChanged = "price_changed"
	PriceCheckStatusSoldOut      = "sold_out"
)

type RoomRef struct {
	RoomId     string `json:"room_id"`
	RateId     string `json:"rate_id"`
	TotalPrice string `json:"total_price"`
	RoomName   string `json:"room_name"`
}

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

type Property struct {
	PropertyId string     `json:"property_id"`
	CheckIn    CheckInObj `json:"checkin"`
}
type CheckInObj struct {
	BeginTime           string `json:"begin_time`
	EndTime             string `json:"end_time"`
	Instructions        string `json:"instructions"`
	SpecialInstructions string `json:"special_instructions"`
}
type PropertyIDsList struct {
	Ids []string `json:"property_ids"`
}
type SearchResponse struct {
	Hotels []*Hotel
}
type BookingRef struct {
	CancelUrl    string
	RetrieveUrl  string
	AffiliateRef string
	ItineraryId  string
}
type PreBookingRequest struct {
	Token      string
	PropertyId int
	RoomId     int
	RateId     int
}
type PriceCheckRequest struct {
	Token      string
	PropertyId string
	RoomId     string
	RateId     string
}
type PriceCheckResponse struct {
	Status           string              `json:"status"`
	Links            *LinksObj           `json:"links"`
	OccupancyPricing map[string]NumObj   `json:"occupancy_pricing"`
	PriceCheckError  *RapidResponseError `json:"-"`
}
type LinksObj struct {
	Book *BookObj `json:"book"`
}
type BookObj struct {
	Method string `json:"method"`
	HRef   string `json:"href"`
}
type PreBookingResponse struct {
	Status           string
	OccupancyPricing *OccupancyPricing
}

type BookingRequest struct {
	AffiliateReferenceId         string                 `json:"affiliate_reference_id"`
	Hold                         bool                   `json:"hold"`
	Email                        string                 `json:"email"`
	Phone                        *Phone                 `json:"phone"`
	RoomBooks                    []*RoomBook            `json:"rooms"`
	Payments                     []*rapidmodels.Payment `json:"payments"`
	AffiliateMetadata            string                 `json:"affiliate_meatadata"`
	TaxRegistrationNumber        string                 `json:"tax_registration_number"`
	TravellerHandlingInstruction string                 `json:"traveler_handling_instructions"`
}

type BookingResponse struct {
	ItineraryId  string              `json:"itinerary_id"`
	Links        *ItineraryLinks     `json:"links"`
	BookingError *RapidResponseError `json:"-"`
}

type RapidResponseError struct {
	Type    string       `json:"type"`
	Message string       `json:"message"`
	Errors  []*ErrorItem `json:"errors"`
}

type ErrorItem struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type ItineraryLinks struct {
	RetrieveLinks *RetrieveLink `json:"retrieve"`
	ResumeLinks   *ResumeLink   `json:"resume"`
	CancelLinks   *CancelLink   `json:"cancel"`
}
type RetrieveLink struct {
	Method string `json:"method"`
	HRef   string `json:"href"`
}
type ResumeLink struct {
	Method string `json:"method"`
	HRef   string `json:"href"`
}
type CancelLink struct {
	Method string `json:"method"`
	HRef   string `json:"href"`
}

func (m *SearchRequest) Clone() *SearchRequest {
	var searchRequest *SearchRequest
	roomresutils.Clone(m, &searchRequest)
	return searchRequest
}

type OccupancyPricing struct {
	OccupancyPricingId *OccupancyPricingId
}
type OccupancyPricingId struct {
	Nightly []*Price
	Totals  *Totals
}
type Totals struct {
	StrikeThrough *StrikeThrough `json:"strikethrough"`
	Exclusive     *Exclusive
	Inclusive     *Inclusive
}
type StrikeThrough struct {
	RequestCurrency *RequestCurrency `json:"request_currency"`
}
type RequestCurrency struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}
type Exclusive struct {
	BillableCurrency *Currency `json:"billable_currency"`
	RequestCurrency  *Price    `json:"request_currency"`
}
type BillableCurrency struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type Inclusive struct {
	BillableCurrency *BillableCurrency `json:"billable_currency"`
	RequestCurrency  *RequestCurrency  `json:"request_currency"`
}
type Price struct {
	Type     string
	Value    string
	Currency string
}

type RoomBook struct {
	Title      string `json:"title"`
	GivenName  string `json:"given_name"`
	FamilyName string `json:"family_name"`
	// Email      string `json:"email"`
	// Phone      *Phone `json:"phone"`
}

type CancelBookRequest struct {
	Token string
}

type Error struct {
	ErrorType string `json:"ErrorType"`
	Message   string `json:"Message"`
}

type Hotel struct {
	PropertyId          string  `json:"property_id"`
	Rooms               []*Room `json:"rooms"`
	Links               *Links  `json:"links"`
	HotelScore          int64   `json:"score"`
	CheckInInstructions string  `json:"check_in_instructions"`
	SpecialInstructions string  `json:"special_instructions"`
}

func (m *Hotel) DepositRequired() bool {

	if m.Rooms != nil {

		for _, room := range m.Rooms {

			if room.Rates != nil {

				for _, rate := range room.Rates {

					if rate.DepositRequired {
						return true
					}
				}
			}
		}
	}

	return false
}

type Room struct {
	Id       string  `json:"id"`
	RoomName string  `json:"room_name"`
	Rates    []*Rate `json:"rates"`
}
type ValueAdd struct {
	// Id          int    `json:"id"`
	Id          string `json:"id"`
	Description string `json:"name"`
}

func (m *Rate) IncludesBreakfast() bool {

	for _, valueAdd := range m.ValueAdds {
		if strings.Contains(strings.ToLower(valueAdd.Description), "breakfast") {
			return true
		}

		if strings.Contains(strings.ToLower(valueAdd.Description), "inclusive") {
			return true
		}
	}

	return false
}

type Rate struct {
	Id                      string                    `json:"id"`
	AvailableRooms          int                       `json:"available_rooms"`
	Refundable              bool                      `json:"refundable"`
	FencedDeal              bool                      `json:"fenced_deal"`
	FencedDealAvailable     bool                      `json:"fenced_deal_available"`
	DepositRequired         bool                      `json:"deposit_required"`
	MerchantOfRecord        string                    `json:"merchant_of_record"`
	RateLinks               *RateLinks                `json:"links"`
	OccupancyPricing        map[string]NumObj         `json:"occupancy_pricing"`
	CancelPenalty           []*PenaltyObj             `json:"cancel_penalties"`
	NonRefundableDateRanges []*NonRefundableDateRange `json:"nonrefundable_date_ranges"`
	BedGroups               map[string]BedGroupsObj   `json:"bed_groups"`
	ValueAdds               map[string]*ValueAdd      `json:"amenities"`
	Promotions              *Promotion                `json:"promotions"`
}
type BedGroupsObj struct {
	Id            string           `json:"id"`
	Description   string           `json:"description"`
	BedgroupLinks *BedGroupLinkObj `json:"links"`
}
type BedGroupLinkObj struct {
	PriceCheck *PriceCheck `json:"price_check"`
}
type PenaltyObj struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	Nights   string `json:"nights"`
	Percent  string `json:"percent"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type NonRefundableDateRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// num:=OccupancyPricing["1"];
// num.Nightly[0].value
type Night struct {
	Type     string `json:"type"`
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type NumObj struct {
	Nights [][]*Night `json:"nightly"`
	Totals *TotalsObj `json:"totals"`
	Fees   *Fees      `json:"fees"`
}
type Fees struct {
	ResortFee    *ResortFee `json:"resort_fee"`
	MandatoryFee *ResortFee `json:"mandatory_fee"`
	MandatoryTax *ResortFee `json:"mandatory_tax"`
}
type ResortFee struct {
	BillableCurrency *BillableCurrency `json:"billable_currency"`
	RequestCurrency  *RequestCurrency  `json:"request_currency"`
	Scope            string            `json:"scope"`
	Frequency        string            `json:"frequency"`
}
type TotalsObj struct {
	StrikeThrough     *StrikeThrough `json:"strikethrough"`
	Inclusive         *Inclusive     `json:"inclusive"`
	PropertyInclusive *Inclusive     `json:"property_inclusive"`
	Exclusive         *Exclusive     `json:"exclusive"`
	GrossProfit       *Inclusive     `json:"gross_profit"`
}

type NightlyObj struct {
	Type     string `json:"type"`
	Value    string `json:"value"`
	Currency string `json:"currency"`
}
type BedGruops struct {
	// need to confirm this field

}
type NumberName struct {
	Id          string          `json:"id"`
	Description string          `json:"description"`
	Links       PriceCheckLinks `json:"links"`
}
type BedId struct {
	Id          int
	Description string
	Links       *PriceCheckLinks
}
type PriceCheckLinks struct {
	PriceCheck *PriceCheck
}
type PriceCheck struct {
	Method string `json:"method"`
	HRef   string `json:"href"`
}
type RateLinks struct {
	PaymentOptions  *PaymentOptions  `json:"payment_options"`
	DepositPolicies *DepositPolicies `json:"deposit_policies"`
}
type PaymentOptions struct {
	Method  string `json:"method"`
	Href    string `json:"href"`
	Expires string `json:"expires"`
}
type DepositPolicies struct {
	Method  string `json:"method"`
	Href    string `json:"href"`
	Expires string `json:"expires"`
}
type Links struct {
	AdditionalRates *AdditionalRates
	Recommendations *Recommendations
}
type AdditionalRates struct {
	Method string
	HRef   string
}
type Recommendations struct {
	Method string
	HRef   string
}

type BookingCancelResponse struct {
	Code             int      `xml:"Code"`
	Cancellationfees []*Price `xml:"CancellationPaymentMethod>cancellationfee"`
}

type BookingInformationRequest struct {
	UserName        string
	Password        string
	Language        string
	ArrivalDateFrom string
	ArrivalDateTo   string
	BookingID       string
	Reference       string
	CreatedDateFrom string
	CreatedDateTo   string
}

type BookingInformationResponse struct {
	ItineraryId      string        `json:"itinerary_id"`
	CreationDateTime string        `json:"creation_date_time"`
	Rooms            []*RoomOnBook `json:"rooms"`

	Phone *Phone `json:"phone"`
}

type RoomOnBook struct {
	Id         string            `json:"id"`
	BedGroupId string            `json:"bed_group_id"`
	CancelLink *CancelLink       `json:"cancel"`
	Links      *BookInfoLinksObj `json:"links"`

	Rate   *BookingRoomRate `json:"rate"`
	Status string           `json:"status"`
}

type BookingRoomRate struct {
	Pricing                 *NumObj                   `json:"pricing"`
	CancelRefund            *CancelRefund             `json:"cancel_refund"`
	Refundable              bool                      `json:"refundable"`
	CancelPenalty           []*PenaltyObj             `json:"cancel_penalties"`
	NonRefundableDateRanges []*NonRefundableDateRange `json:"nonrefundable_date_ranges"`
}

type CancelRefund struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type BookInfoLinksObj struct {
	CancelLink *CancelLink `json:"cancel"`
}
type PreBookNote struct {
	StartDate string `xml:"start_date,attr"`
	EndDate   string `xml:"end_date,attr"`
	Text      string `xml:"text"`
}
type CancellationPolicy struct {
	Deadline   string `xml:"deadline"`
	Percentage string `xml:"percentage"`
	Text       string `xml:"text"`
}

type PreBookResponse struct {
	XMLName              xml.Name              `json:"preBookResult"`
	Notes                []*PreBookNote        `json:"Notes>Note"`
	PreBookCode          string                `json:"PreBookCode"`
	Price                string                `json:"Price"`
	CancellationPolicies []*CancellationPolicy `json:"CancellationPolicies>CancellationPolicy"`
	Error                *Error                `json:"Error"`
	RoomId               string                `json:"-"`
	Rooms                int                   `json:"-"`
	Adults               int                   `json:"-"`
	Children             int                   `json:"-"`
	ChildrenAges         string                `json:"-"`
	Infant               int                   `json:"-"`
	MealId               string                `json:"-"`
	Guests               []*models.Guest       `json:"-"`
}

type Promotion struct {
	ValueAdds map[string]*ValueAdds `json:"value_adds"`
	Deal      *Deal                 `json:"deal"`
}

type ValueAdds struct {
	Id          string `json:"id"`
	Description string `json:"description"`
	Category    string `json:"category"`
	OfferType   string `json:"offer_type"`
	Frequency   string `json:"frequency"`
	PersonCount int    `json:"person_count"`
}

type Deal struct {
	Id          string `json:"id"`
	Description string `json:"description"`
}

type PaymentOptionResposne struct {
	CreditCard *CreditCard `json:"credit_card"`
}

type DepositPolicy struct {
	Amount    string `json:"amount"`
	Due       string `json:"due"`
	Nights    string `json:"nights"`
	Remainder bool   `json:"remainder"`
	Percent   string `json:"percent"`
}

type CreditCard struct {
	Name        string        `json:"name"`
	CardOptions []*CardOption `json:"card_options"`
}

type CardOption struct {
	Name              string `json:"name"`
	CardType          string `json:"card_type"`
	ProcessingCountry string `json:"processing_country"`
}
