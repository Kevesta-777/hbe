package booking

type Meta struct {
	Ruid string `json:"ruid"`
}
type SearchBlockRequest struct {
	CheckIn                string         `json:"checkin"`  //The arrival date. Must be within 500 days in the future and in the format yyyy-mm-dd.
	CheckOut               string         `json:"checkout"` //The departure date. Must be later than {checkin}. Must be between 1 and 30 days after {checkin}. Must be within 500 days in the future and in the format yyyy-mm-dd.
	HotelIds               []string       `json:"hotel_ids"`
	AffiliateId            int            `json:"affiliate_id"` //Application affiliate id
	BlockIds               []string       `json:"block_ids"`
	Currency               string         `json:"currency"`
	DetailLevel            int            `json:"detail_level"` //Block's information detail level. If set to 1 returns policy, photos and texts information per block. This parameter cannot be set to 1 if hotel_ids is greater than 1.
	Extras                 string         `json:"extras"`       //max_rooms_in_reservation, group_recommendations, number_of_rooms_left, policies, addon_type, net_price, address_required, just_booked, payment_terms, smoking_status, facilities, extra_beds, max_children_free_age, additional_room_info, all_extra_charges, mealplans, deal_lastm, cc_required, postcard_photo, photos, all_prices, cancellation_info, deal_flash, max_children_free, deal_smart, addons, room_type_id, internet, rack_rates, if_no_cc_allowed, extra_charges, if_domestic_no_cc, important_information
	HttpsPhotos            int            `json:"https_photos"` //Return requested photo URLs with the HTTPS
	Language               string         `json:"language"`
	LimitIncrementalPrices int            `json:"limit_incremental_prices"` //Limit the number of incremental prices returned per block. Added for meta partners that only need the first one.
	Num_rooms              int            `json:"num_rooms"`                //Takes a number of rooms to put guests into
	Rooms                  []*RoomRequest `json:"rooms"`
	ShowOnlyTest           int            `json:"show_only_test"` //Show blocks from only test hotels (useful for debugging).
	ShowTest               int            `json:"show_test"`      //Show blocks from test hotels (useful for debugging).
}

type SearchBlockResponse struct {
	Result []*BlockItem `json:"result"`
	Meta   *Meta        `json:"meta"`
}

type SearchHotelRequest struct {
	CheckIn        string         `json:"checkin"`
	CheckOut       string         `json:"checkout"`
	Rooms          []*RoomRequest `json:"rooms"`
	Extras         string         `json:"extras"` //hotel_details, room_amenities, room_details, hotel_amenities, add_cheapest_breakfast_rate, payment_terms, room_policies
	CityIds        []string       `json:"city_ids"`
	HotelIds       []string       `json:"hotel_ids"`
	RegionIds      []string       `json:"region_ids"`
	Countries      []string       `json:"countries"`
	Currency       string         `json:"currency"`
	Airport        string         `json:"airport"`
	Radius         float32        `json:"radius"`
	Filter         string         `json:"filter"` //free_cancellation, non_refundable
	GuestCountry   string         `json:"guest_country"`
	Language       string         `json:"language"`
	MaxPrice       int            `json:"max_price"`
	MinPrice       int            `json:"min_price"`
	MealPlan       string         `json:"mealplan"`
	MinReviewScore float32        `json:"min_review_score"`
	NoRooms        string         `json:"no_rooms"`
	Offset         int            `json:"offset"`
	OrderBy        string         `json:"order_by"`
	OrderDir       string         `json:"order_dir"`
	Rows           int            `json:"rows"`
	Longitude      float32        `json:"longitude"`
	Latitude       float32        `json:"latitude"`
	Stars          []int          `json:"stars"`
}

type RoomRequest struct {
	Adults   int
	Children int
	Ages     []int
}

type RoomRef struct {
	BlockId string
	RoomId  int
}

type SearchHotelResponse struct {
	Result []*HotelItem `json:"result"`
	Meta   *Meta        `json:"meta"`
}

type BlockItem struct {
	Policies                    []*Policy    `json:"policies"`
	CcRequired                  string       `json:"cc_required"`
	MaxRoomsInReservation       int          `json:"max_rooms_in_reservation"`
	QualifiesForNoCcReservation string       `json:"qualifies_for_no_cc_reservation"`
	AddressRequired             string       `json:"address_required"`
	IsFlashDeal                 bool         `json:"is_flash_deal"`
	CheckOut                    string       `json:"checkout"`
	HotelUrl                    string       `json:"hotel_url"`
	DomesticNoCc                string       `json:"domestic_no_cc"`
	DeepLinkUrl                 string       `json:"deep_link_url"`
	LicenseNumber               string       `json:"license_number"`
	CvcRequired                 string       `json:"cvc_required"`
	HotelId                     int          `json:"hotel_id"`
	CheckIn                     string       `json:"checkin"`
	ImportantInformation        string       `json:"important_information"`
	Blocks                      []*BlockData `json:"block"`
}

type BlockData struct {
	MaxChildrenFreeAge       int                 `json:"max_children_free_age"`
	InternetIncluded         string              `json:"internet_included"`
	AllInclusive             bool                `json:"all_inclusive"`
	Facilities               string              `json:"facilities"`
	RoomId                   int                 `json:"room_id"`
	HalfBoard                bool                `json:"half_board"`
	Name                     string              `json:"name"`
	BreakfastIncluded        bool                `json:"breakfast_included"`
	FreeWifi                 string              `json:"free_wifi"`
	LunchIncluded            bool                `json:"lunch_included"`
	NumberOfRoomsLeft        int                 `json:"number_of_rooms_left"`
	RoomSurfaceInM2          float32             `json:"room_surface_in_m2"`
	RoomTypeId               int                 `json:"room_type_id"`
	DepositRequired          bool                `json:"deposit_required"`
	MaxOccupancy             int                 `json:"max_occupancy"`
	Taxes                    string              `json:"taxes"`
	CotAvailable             bool                `json:"cot_available"`
	CcRequired               bool                `json:"cc_required"`
	IsFlashDeal              bool                `json:"is_flash_deal"`
	IsSmartDeal              bool                `json:"is_smart_deal"`
	IsChinaPosRate           bool                `json:"is_china_pos_rate"`
	DinnerIncluded           bool                `json:"dinner_included"`
	PaymentTerms             *PaymentTerms       `json:"payment_terms"`
	RefundableUntil          string              `json:"refundable_until"`
	CancellationType         string              `json:"cancellation_type"`
	Smoking                  int                 `json:"smoking"`
	JustBooked               string              `json:"just_booked"`
	Refundable               bool                `json:"refundable"`
	RoomDescription          string              `json:"room_description"`
	MinPrice                 *PriceItem          `json:"min_price"`
	IsLastMinuteDeal         string              `json:"is_last_minute_deal"`
	Photos                   string              `json:"photos"`
	BlockId                  string              `json:"block_id"`
	IncrementalPrice         []*PriceItem        `json:"incremental_price"`
	FullBoard                bool                `json:"full_board"`
	CancellationInfo         []*CancellationInfo `json:"cancellation_info"`
	MealplanDescription      string              `json:"mealplan_description"`
	MaxChildrenFree          int                 `json:"max_children_free"`
	LastMinuteDealPercentage int                 `json:"last_minute_deal_percentage"`
}

type HotelItem struct {
	Price                 float32                `json:"price"`
	HotelName             string                 `json:"hotel_name"`
	Rooms                 []*Room                `json:"rooms"`
	CheckInTime           *CheckInTime           `json:"checkin_time"`
	PostCode              string                 `json:"postcode"`
	HotelId               int                    `json:"hotel_id"`
	HotelCurrencyCode     string                 `json:"hotel_currency_code"`
	Stars                 string                 `json:"stars"`
	Address               string                 `json:"address"`
	Country               string                 `json:"country"`
	DefaultLanguage       string                 `json:"default_language"`
	DeepLinkUrl           string                 `json:"deep_link_url"`
	CcRequired            string                 `json:"cc_required"`
	ReviewNr              int                    `json:"review_nr"`
	ReviewScore           float32                `json:"review_score"`
	DirectPayment         bool                   `json:"direct_payment"`
	Location              *Location              `json:"location"`
	HotelUrl              string                 `json:"hotel_url"`
	CvcRequired           string                 `json:"cvc_required"`
	NetPrice              float32                `json:"net_price"`
	HotelAmenities        []*string              `json:"hotel_amenities"`
	ReviewScoreWord       string                 `json:"review_score_word"`
	Photo                 string                 `json:"photo"`
	CheapestBreakfastRate *CheapestBreakfastRate `json:"cheapest_breakfast_rate"`
}

type PaymentTerms struct {
	Name                    string `json:"name"`
	CancellationDescription string `json:"cancellation_description"`
	PrepaymentDescription   string `json:"prepayment_description"`
}

type PriceItem struct {
	Currency              string                 `json:"currency"`
	Price                 float32                `json:"price"`
	ExtraChargesBreakdown *ExtraChargesBreakdown `json:"extra_charges_breakdown"`
}

type ExtraChargesBreakdown struct {
	NetPrice     float32        `json:"net_price"`
	ExtraCharges []*ExtraCharge `json:"extra_charge"`
}

type Photo struct {
	UrlOriginal string `json:"url_original"`
	PhotoId     int    `json:"photo_id"`
	UrlSquare60 string `json:"url_square60"`
	UrlMax300   string `json:"url_max300"`
}

type CancellationInfo struct {
	GuestCurrencyFee       float32 `json:"guest_currency_fee"`
	From                   string  `json:"from"`
	Until                  string  `json:"until"`
	GuestCurrency          string  `json:"guest_currency"`
	GuestCurrencyFeePretty string  `json:"guest_currency_fee_pretty"`
	Currency               string  `json:"currency"`
	Fee                    float32 `json:"fee"`
	Timezone               string  `json:"timezone"`
}

type Policy struct {
	items   []string `json:"items"`
	content string   `json:"content"`
	class   string   `json:"class"`
}

type CheapestBreakfastRate struct {
	NetPrice int     `json:"net_price"`
	price    int     `json:"price"`
	Rooms    []*Room `json:"rooms"`
}

type Location struct {
	Longitude string `json:"longitude"`
	Latitude  string `json:"latitude"`
}

type Room struct {
	RoomTypeId                   int            `json:"room_type_id"`
	Adults                       int            `json:"adults"`
	Price                        float32        `json:"price"`
	Children                     []*string      `json:"children"`
	RoomId                       int            `json:"room_id"`
	DepositRequired              bool           `json:"deposit_required"`
	RefundableUntil              string         `json:"refundable_until"`
	BlockId                      string         `json:"block_id"`
	Refundable                   bool           `json:"refundable"`
	RoomName                     string         `json:"room_name"`
	NumRoomsAvailableAtThisPrice int            `json:"num_rooms_available_at_this_price"`
	BreakfastCost                int            `json:"breakfast_cost"`
	FullBoard                    string         `json:"full_board"`
	AllInclusive                 bool           `json:"all_inclusive"`
	PaymentTerms                 *PaymentTerm   `json:"payment_terms"`
	BreakfastIncluded            bool           `json:"breakfast_included"`
	HalfBoard                    string         `json:"half_board"`
	NetPrice                     float32        `json:"net_price"`
	RoomAmenities                []string       `json:"room_amenities"`
	CancellationType             string         `json:"cancellation_type"`
	RoomPolicies                 []*RoomPolicy  `json:"room_policies"`
	ExtraCharge                  []*ExtraCharge `json:"extra_charge"`
}

type PaymentTerm struct {
	Name                    string `json:"name"`
	PrepaymentDescription   string `json:"prepayment_description"`
	CancellationDescription string `json:"cancellation_description"`
}

type RoomPolicy struct {
	Content        string `json:"content"`
	MealplanVector int    `json:"mealplan_vector"`
	Class          string `json:"class"`
}

type ExtraCharge struct {
	NameId          int     `json:"name_id"`
	ChargeAmount    float32 `json:"charge_amount"`
	Type            string  `json:"type"`
	ChargePriceMode int     `json:"charge_price_mode"`
	Amount          float32 `json:"amount"`
	Name            string  `json:"name"`
	Excluded        bool    `json:"excluded"`
}

type CheckInTime struct {
	Until string `json:"until"`
	From  string `json:"from"`
}

type BookingDetailRequest struct {
	CheckinFrom      string   `json:"checkin_from,omitempty"`
	CheckinUntil     string   `json:"checkin_until,omitempty"`
	CheckoutFrom     string   `json:"checkout_from,omitempty"`
	CheckoutUntil    string   `json:"checkout_until,omitempty"`
	CreatedFrom      string   `json:"created_from,omitempty"`
	CreatedUntil     string   `json:"created_until,omitempty"`
	ELastChange      string   `json:"last_change,omitempty"`
	LocalFeeCurrency string   `json:"local_fee_currency,omitempty"`
	Offset           int      `json:"offset,omitempty"`
	Options          []string `json:"options,omitempty"`
	ReservationId    int      `json:"reservation_id,omitempty"`
	Rows             int      `json:"rows,omitempty"`
}

type BookingDetailResponse struct {
	Bookings []*Booking `json:"result"`
}

type Booking struct {
	HotelAddress       string                    `json:"hotel_address"`
	ReservationId      int                       `json:"reservation_id"`
	Created            string                    `json:"created"`
	GuestPriceLocal    float32                   `json:"guest_price_local"`
	FeeCalculationDate string                    `json:"fee_calculation_date"`
	CancellationDate   string                    `json:"cancellation_date"`
	BookerFirstname    string                    `json:"booker_firstname"`
	HotelName          string                    `json:"hotel_name"`
	EuroFee            float32                   `json:"euro_fee"`
	NrGuests           int                       `json:"nr_guests"`
	HotelId            int                       `json:"hotel_id"`
	FeePercentage      float32                   `json:"fee_percentage"`
	Language           string                    `json:"language"`
	Creditslip         string                    `json:"creditslip"`
	AffiliateId        int                       `json:"affiliate_id"`
	TotalRoomNights    int                       `json:"total_room_nights"`
	GuestCountry       string                    `json:"guest_country"`
	PriceLocal         float32                   `json:"price_local"`
	PriceEuro          float32                   `json:"price_euro"`
	BookerPhone        string                    `json:"booker_phone"`
	StayProbability    float32                   `json:"stay_probability"`
	KeyCollectionInfo  *KeyCollectionInfo        `json:"key_collection_info"`
	Pincode            string                    `json:"pincode"`
	Checkin            string                    `json:"checkin"`
	LoyaltyMemberId    string                    `json:"loyalty_member_id"`
	GuestCity          string                    `json:"guest_city"`
	Charges            *Charges                  `json:"charges"`
	NrRooms            int                       `json:"nr_rooms"`
	HotelZipcode       string                    `json:"hotel_zipcode"`
	DestinationName    string                    `json:"destination_name"`
	HotelCountrycode   string                    `json:"hotel_countrycode"`
	GuestPriceEuro     float32                   `json:"guest_price_euro"`
	LocalFee           float32                   `json:"local_fee"`
	Url                string                    `json:"url"`
	AffiliateLabel     string                    `json:"affiliate_label"`
	HotelFax           string                    `json:"hotel_fax"`
	Ttv                *Ttv                      `json:"ttv"`
	GuestName          string                    `json:"guest_name"`
	CancellationInfo   []*CancellationInfoSimple `json:"cancellation_info"`
	Checkout           string                    `json:"checkout"`
	BookerEmail        string                    `json:"booker_email"`
	Currency           string                    `json:"currency"`
	BookerLastname     string                    `json:"booker_lastname"`
	Status             string                    `json:"status"`
	Rooms              []*RoomSimple             `json:"rooms"`
	BookerMailinglist  string                    `json:"booker_mailinglist"`
	DestinationUfi     int                       `json:"destination_ufi"`
	ChainIds           string                    `json:"chain_ids"`
}

type KeyCollectionInfo struct {
	HowToCollect           string                  `json:"how_to_collect"`
	OtherText              string                  `json:"other_text"`
	AlternativeKeyLocation *AlternativeKeyLocation `json:"alternative_key_location"`
	KeyLocation            string                  `json:"key_location"`
	ChainIds               string                  `json:"chain_ids"`
}

type AlternativeKeyLocation struct {
	City    string `json:"city"`
	Address string `json:"address"`
	Zip     string `json:"zip"`
}

type Charges struct {
	Excluded       *Excluded `json:"excluded"`
	TransactionSum float32   `json:"transaction_sum"`
	Included       *Included `json:"included"`
}

type Excluded struct {
	Charge53 float32 `json:"charge53"`
}

type Included struct {
	Charge21 float32 `json:"charge21"`
}

type Ttv struct {
	Amount   float32 `json:"amount"`
	Currency string  `json:"currency"`
}

type CancellationInfoSimple struct {
	Until    string  `json:"until"`
	Timezone string  `json:"timezone"`
	Fee      float32 `json:"fee"`
	From     string  `json:"from"`
	Currency string  `json:"currency"`
}
type RoomSimple struct {
	Name   string `json:"name"`
	Id     int    `json:"id"`
	RresId int    `json:"rres_id"`
}
