package model

import (
	"roomres/constants"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
	"roomres/model/strategy"
	"roomres/utils"
	"time"
)

type HotelDetailRequest struct {
	AgencyId   int `json:"agencyId"`
	UserId     int `json:"userId"`
	ProviderId int `json:"providerId"`

	AutocompleteId     int  `json:"autocompleteId"`
	HotelFilterId      int  `json:"hotelFilterId"`
	RecommendationOnly bool `json:"recommendationOnly"`

	Packaging bool `json:"packaging"`

	CheckIn     string    `json:"checkIn"`
	CheckInTime time.Time `json:"-"`

	CheckOut     string    `json:"checkOut"`
	CheckOutTime time.Time `json:"-"`

	RequestedRooms []*models.RoomRequest `json:"rooms"`

	MaxPrice    float32   `json:"maxPrice"`
	MinPrice    float32   `json:"minPrice"`
	StarRatings []float32 `json:"starRatings"`

	SortType string `json:"sortType"`

	PageIndex int    `json:"pageIndex"`
	PageSize  int    `json:"pageSize"`
	Type      string `json:"type"`

	Eancsid      string `json:"eancsid"`
	RoomId       string `json:"roomId"`
	RoomRateCode string `json:"roomRateCode"`
	ExternalRef  string `json:"externalRef"`

	ActionId         string `json:"actid"`
	StrategyGroupId  int    `json:"strategyGroupId"`
	StrategyGroupIds string `json:"strategyGroupIds"`

	FilterFlags int `json:"filterFlags"`
}

func (m *HotelDetailRequest) GetLos() int {
	return int(m.CheckOutTime.Sub(m.CheckInTime).Hours() / 24.0)
}

func (m *HotelDetailRequest) FilterRoomOnly() bool {
	return (!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_RO) && !utils.CheckFlag(m.FilterFlags, constants.HP_Filter_BB)) ||
		utils.CheckFlag(m.FilterFlags, constants.HP_Filter_RO)
}

func (m *HotelDetailRequest) FilterBedAndBreakfast() bool {
	return (!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_RO) && !utils.CheckFlag(m.FilterFlags, constants.HP_Filter_BB)) ||
		utils.CheckFlag(m.FilterFlags, constants.HP_Filter_BB)
}

func (m *HotelDetailRequest) FilterNonRefundable() bool {
	return (!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_NR) && !utils.CheckFlag(m.FilterFlags, constants.HP_Filter_FOC)) ||
		utils.CheckFlag(m.FilterFlags, constants.HP_Filter_NR)
}

func (m *HotelDetailRequest) FilterFreeCancellation() bool {
	return (!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_NR) && !utils.CheckFlag(m.FilterFlags, constants.HP_Filter_FOC)) ||
		utils.CheckFlag(m.FilterFlags, constants.HP_Filter_FOC)
}

func (m *HotelDetailRequest) FilterPay7Days() bool {
	return (!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_Pay_7Days) &&
		!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_Pay_Later)) ||
		utils.CheckFlag(m.FilterFlags, constants.HP_Filter_Pay_7Days)
}

func (m *HotelDetailRequest) FilterPayLater() bool {
	return (!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_Pay_7Days) &&
		!utils.CheckFlag(m.FilterFlags, constants.HP_Filter_Pay_Later)) ||
		utils.CheckFlag(m.FilterFlags, constants.HP_Filter_Pay_Later)
}

type HotelDetailResponse struct {
	HotelId                int                               `json:"id"`
	Name                   string                            `json:"name"`
	Address                string                            `json:"address"`
	Address1               string                            `json:"address1"`
	Address2               string                            `json:"address2"`
	City                   string                            `json:"city"`
	State                  string                            `json:"state"`
	Postcode               string                            `json:"postcode"`
	Country                string                            `json:"country"`
	Lat                    string                            `json:"lat"`
	Lon                    string                            `json:"lon"`
	TripAdvisorRating      int                               `json:"tripAdvisorRating"`
	TripAdvisorReviewCount int                               `json:"tripAdvisorReviewCount"`
	TripAdvisorRatingUrl   string                            `json:"tripAdvisorRatingUrl"`
	NonRefundable          bool                              `json:"non_refundable"`
	StarRating             float32                           `json:"star_rating"`
	GuestRating            *hotelprovidercontent.GuestRating `json:"guest_rating"`
	IsRecommendation       bool                              `json:"isRecommendation"`
	AllPaxNamesRequired    bool                              `json:"all_pax_names_required"`
	ExternalRef            string                            `json:"external_ref"`
	Description            *HotelDescription                 `json:"description,omitempty"`
	Commission             float32                           `json:"commission,omitempty"`
	HotelNotes             string                            `json:"hotel_notes,omitempty"`
	CancelPolicies         string                            `json:"cancel_policies,omitempty"`
	Rooms                  []*HotelRoom                      `json:"rooms"`
	Images                 []*HotelImage                     `json:"images"`
	Attributes             []*Attribute                      `json:"attributes"`
	Meta                   *Meta                             `json:"meta"`
	RecommendedRooms       *RecommendedRooms                 `json:"recommendedRooms"`
	CommissionMessage      string                            `json:"commission_message"`

	HotelFees                       string `json:"hotelFees"`
	HotelCheckInInstructions        string `json:"hotelCheckInInstructions"`
	HotelSpecialCheckInInstructions string `json:"hotelSpecialCheckInInstructions"`
}

type RecommendedRooms struct {
	ExclusiveIndex          int     `json:"exclusiveIndex"`
	ExclusiveValue          float32 `json:"exclusiveValue"`
	CheapestRateIndex       int     `json:"cheapestRateIndex"`
	CheapestRateValue       float32 `json:"cheapestRateValue"`
	SecondCheapestRateIndex int     `json:"secondCheapestRateIndex"`
	SecondCheapestRateValue float32 `json:"secondCheapestRateValue"`
	ThirdCheapestRateIndex  int     `json:"thirdCheapestRateIndex"`
	ThirdCheapestRateValue  float32 `json:"thirdCheapestRateValue"`

	CheapestRoomIndexes []int     `json:"cheapestRoomIndexes"`
	CheapestRateValues  []float32 `json:"cheapestRateValues"`

	CheapestRefundableIndex int     `json:"cheapestRefundableIndex"`
	CheapestRefundableValue float32 `json:"cheapestRefundableValue"`

	CheapestRateBreakfastIndex int     `json:"cheapestRateBreakfastIndex"`
	CheapestRateBreakfastValue float32 `json:"cheapestRateBreakfastValue"`

	CheapestRefundableWithBreakfastIndex int     `json:"cheapestRefundableWithBreakfastIndex"`
	CheapestRefundableWithBreakfastValue float32 `json:"cheapestRefundableWithBreakfastValue"`

	CheapestIncludeSuitIndex int     `json:"cheapestIncludeSuitIndex"`
	CheapestIncludeSuitValue float32 `json:"cheapestIncludeSuitValue"`

	CheapestRefundableIncludeSuitIndex int     `json:"cheapestRefundableIncludeSuitIndex"`
	CheapestRefundableIncludeSuitValue float32 `json:"cheapestRefundableIncludeSuitValue"`

	CheapestRateBreakfastIncludeSuitIndex int     `json:"cheapestRateBreakfastIncludeSuitIndex"`
	CheapestRateBreakfastIncludeSuitValue float32 `json:"cheapestRateBreakfastIncludeSuitValue"`

	CheapestRefundableWithBreakfastIncludeSuitIndex int     `json:"cheapestRefundableWithBreakfastIncludeSuitIndex"`
	CheapestRefundableWithBreakfastIncludeSuitValue float32 `json:"cheapestRefundableWithBreakfastIncludeSuitValue"`

	CheapestIncludeDeluxeIndex int     `json:"cheapestIncludeDeluxeIndex"`
	CheapestIncludeDeluxeValue float32 `json:"cheapestIncludeDeluxeValue"`

	CheapestRefundableIncludeDeluxeIndex int     `json:"cheapestRefundableIncludeDeluxeIndex"`
	CheapestRefundableIncludeDeluxeValue float32 `json:"cheapestRefundableIncludeDeluxeValue"`

	CheapestRateBreakfastIncludeDeluxeIndex int     `json:"cheapestRateBreakfastIncludeDeluxeIndex"`
	CheapestRateBreakfastIncludeDeluxeValue float32 `json:"cheapestRateBreakfastIncludeDeluxeValue"`

	CheapestRefundableWithBreakfastIncludeDeluxeIndex int     `json:"cheapestRefundableWithBreakfastIncludeDeluxeIndex"`
	CheapestRefundableWithBreakfastIncludeDeluxeValue float32 `json:"cheapestRefundableWithBreakfastIncludeDeluxeValue"`

	CheapestIncludeFamilyIndex int     `json:"cheapestIncludeFamilyIndex"`
	CheapestIncludeFamilyValue float32 `json:"cheapestIncludeFamilyValue"`

	CheapestRefundableIncludeFamilyIndex int     `json:"cheapestRefundableIncludeFamilyIndex"`
	CheapestRefundableIncludeFamilyValue float32 `json:"cheapestRefundableIncludeFamilyValue"`

	CheapestRateBreakfastIncludeFamilyIndex int     `json:"cheapestRateBreakfastIncludeFamilyIndex"`
	CheapestRateBreakfastIncludeFamilyValue float32 `json:"cheapestRateBreakfastIncludeFamilyValue"`

	CheapestRefundableWithBreakfastIncludeFamilyIndex int     `json:"cheapestRefundableWithBreakfastIncludeFamilyIndex"`
	CheapestRefundableWithBreakfastIncludeFamilyValue float32 `json:"cheapestRefundableWithBreakfastIncludeFamilyValue"`

	CheapestIncludeSuperiorIndex int     `json:"cheapestIncludeSuperiorIndex"`
	CheapestIncludeSuperiorValue float32 `json:"cheapestIncludeSuperiorValue"`

	CheapestRefundableIncludeSuperiorIndex int     `json:"cheapestRefundableIncludeSuperiorIndex"`
	CheapestRefundableIncludeSuperiorValue float32 `json:"cheapestRefundableIncludeSuperiorValue"`

	CheapestRateBreakfastIncludeSuperiorIndex int     `json:"cheapestRateBreakfastIncludeSuperiorIndex"`
	CheapestRateBreakfastIncludeSuperiorValue float32 `json:"cheapestRateBreakfastIncludeSuperiorValue"`

	CheapestRefundableWithBreakfastIncludeSuperiorIndex int     `json:"cheapestRefundableWithBreakfastIncludeSuperiorIndex"`
	CheapestRefundableWithBreakfastIncludeSuperiorValue float32 `json:"cheapestRefundableWithBreakfastIncludeSuperiorValue"`
}

type HotelDescription struct {
	LangCode string `json:"lang"`
	Value    string `json:"value"`
}

type HotelRoom struct {
	Provider              int                        `json:"provider"`
	Id                    string                     `json:"id"`
	RateCode              string                     `json:"rate_code"`
	ActualRateCode        string                     `json:"actual_rate_code"`
	Description           string                     `json:"description"`
	IncludesBreakfast     bool                       `json:"includes_breakfast"`
	NonRefundable         bool                       `json:"non_refundable"`
	AllowBookHold         bool                       `json:"allow_book_hold"`
	Promo                 bool                       `json:"promo"`
	MaxOccupancy          int                        `json:"max_occupancy"`
	MaxAdultWithChildren  int                        `json:"max_adult_with_children"`
	MaxAdult              int                        `json:"max_adult"`
	MaxChildren           int                        `json:"max_children"`
	QuotedOccupancy       int                        `json:"quoted_occupancy"`
	NumAvailable          int                        `json:"num_available"`
	BoardType             string                     `json:"board_type"`
	PricePerNight         float32                    `json:"price_per_night"`
	PricePerNightAllRooms float32                    `json:"price_per_night_all_rooms"`
	PricePerNightRate     float32                    `json:"price_per_night_rate"`
	PricePerNightBase     float32                    `json:"price_per_night_base"`
	GrossProfitOnline     float32                    `json:"-"`
	SurchargeTotal        string                     `json:"surcharge_total"`
	Total                 float32                    `json:"total"`
	BillableTotal         float32                    `json:"billable_total"`
	BillableDueNow        float32                    `json:"billable_due_now"`
	BillablePayAtProperty float32                    `json:"billable_pay_at_property"`
	CommissionableTotal   float32                    `json:"commissionable_total"`
	Commission            float32                    `json:"commission"`
	CommissionPerNight    float32                    `json:"commission_per_night"`
	Nights                int                        `json:"nights"`
	CancellationPolicy    string                     `json:"cancellation_policy"`
	FreeCancellation      string                     `json:"free_cancellation"`
	RoomNotes             string                     `json:"room_notes"`
	LoyaltyPoints         string                     `json:"loyalty_points"`
	BedTypes              []*models.BedType          `json:"bed_types"`
	AllowDefer            bool                       `json:"allow_defer"`
	DeferDays             int                        `json:"defer_days"`
	DeferPaymentDate      string                     `json:"defer_payment_date"`
	CancellationDeadline  string                     `json:"cancellation_deadline"`
	DeferPayInDays        int                        `json:"deferPayInDays"`
	ProviderPayByDate     string                     `json:"-"`
	Surcharges            []*Surcharge               `json:"surcharges"`
	HotelFees             []*Surcharge               `json:"hotelFees"`
	RoomInfo              *models.RoomInfo           `json:"roominfo,omitempty"`
	ProviderRoomInfo      *hotelprovidercontent.Room `json:"provider_roominfo,omitempty"`
	PaymentOptions        []*CardOption              `json:"paymentOptions"` //for payAtHotel payment options, only avaialble at providerId = 23
	//DepositPolicies       []*DepositPolicy           `json:"depositPolicies"` //for payAtHotel payment options, only avaialble at providerId = 23
	BillableCurrency     string `json:"billable_currency"`
	BillablePriceMessage string `json:"billablePriceMessage"`
	OriginalRoomCode     string `json:"originalRoomCode"`
	CommissionMessage    string `json:"commission_message"`
}

func (m *HotelRoom) IsPayLate() bool {
	return m.DeferPayInDays > constants.DEFERRED_PayLate_Days
}

type CardOption struct {
	Name              string `json:"name"`
	CardType          string `json:"card_type"`
	ProcessingCountry string `json:"processing_country"`
}

type DepositPolicy struct {
	Amount   string `json:"amount"`
	Due      string `json:"due"`
	Currency string `json:"currency"`
}

func (m *HotelRoom) CheckRoomImages() bool {

	return m.RoomInfo != nil && m.RoomInfo.CheckRoomImages()
}

func (m *HotelRoom) CheckProviderRoomImages() bool {

	return m.ProviderRoomInfo != nil &&
		m.ProviderRoomInfo.Images != nil &&
		len(m.ProviderRoomInfo.Images) > 0 &&
		m.ProviderRoomInfo.Images[0].Urls != nil &&
		len(m.ProviderRoomInfo.Images[0].Urls) > 0

}

type RoomInfo struct {
	BeddingInfo string           `json:"beddingInfo"`
	Inclusions  []*RoomInclusion `json:"inclusions"`
	Promotions  []*RoomPromotion `json:"promotions"`
	Images      []*RoomImage     `json:"images"`
}

func (m *RoomInfo) CheckRoomImages() bool {
	return m.Images != nil && len(m.Images) > 0
}

type RoomImage struct {
	Caption  string `json:"caption"`
	ImageUrl string `json:"imageUrl"`
}

type RoomPromotion struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Remark string `json:"remark"`
}

type RoomInclusion struct {
	Name string `json:"name"`
}

type Surcharge struct {
	Type        string  `json:"type"`
	Description string  `json:"description"`
	Amount      float32 `json:"amount"`
}
type HotelImage struct {
	Url     string `json:"url"`
	UrlFull string `json:"url_full"`
	Caption string `json:"caption"`
	Default bool   `json:"default"`
}
type Attribute struct {
	Id          int    `json:"id"`
	Type        string `json:"type"`
	SubType     string `json:"sub_type"`
	Description string `json:"description"`
}
type Meta struct {
	Provider                *Provider                         `json:"provider"`
	PaymentMethods          []string                          `json:"payment_methods"`
	AgencyConfigType        string                            `json:"agency_config_type,omitempty"`
	ProfileCurrency         string                            `json:"profile_currency"`
	HotelLoyaltyInfo        *LoyaltyHotelInfo                 `json:"hotel_loyalty_info"`
	GstInfo                 *GstResponse                      `json:"gst_info"`
	StrategyGroupParameters *strategy.StrategyGroupParameters `json:"strategyGroupParameters"`
}

type Provider struct {
	Id      int    `json:"id"`
	Type    string `json:"type"`
	Package bool   `json:"package"`
}

// type HotelLoyaltyInfo struct {
// 	PointsToAmountRatio  float32                 `json:"pointsToAmountRatio"`
// 	LoyaltyPoints        float32                 `json:"loyaltyPoints"`
// 	PendingLoyaltyPoints float32                 `json:"pendingLoyaltyPoints"`
// 	Items                []*HotelLoyaltyInfoItem `json:"items"`
// }

// type HotelLoyaltyInfoItem struct {
// 	HotelId       int     `json:"hotelId"`
// 	RoomTypeCode  string  `json:"roomTypeCode"`
// 	LoyaltyPoints float64 `json:"loyaltyPoints"`
// }
