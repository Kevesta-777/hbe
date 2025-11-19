package bokun

// const SORT_FIELD //[]string{"BEST_SELLING_GLOBAL", "BEST_SELLING_IN_CHANNEL", "ALPHABETIC", "RANDOM"}

// search request
type ActivityQuery struct {
	Page         int            `json:"page"`
	PageSize     int            `json:"pageSize"`
	StartDate    string         `json:"startDate"`
	EndDate      string         `json:"endDate"`
	FacetFilters []*FacetFilter `json:"facetFilters,omitempty"`
	// GendaLocationFilters      *LocationFilters `json:"gendaLocationFilters"`
	// ComboActivity             bool             `json:"comboActivity"`
	// DateFormats               []string         `json:"dateFormats"`
	// ExcludeBoxes              bool             `json:"excludeBoxes"`
	// ExternalId                string           `json:"externalId"`
	Participants      int   `json:"participants"`
	ParticipantsByAge []int `json:"participantsByAge,omitempty"`
	// PublishedSince            string           `json:"publishedSince"`
	SortField string `json:"sortField,omitempty"`
	SortOrder string `json:"sortOrder,omitempty"`
	// StartPointLocationFilters *LocationFilters `json:"startPointLocationFilters"`
	// TextFilter                *TextFilter      `json:"textFilter"`
	// VendorId                  int              `json:"vendorId"`
}

// search request
type ActivityTopRecommendedRequest struct {
	Page      int    `json:"page"`
	PageSize  int    `json:"pageSize"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

// activity detail
type ActivityDto struct {
	Id                            int    `json:"id"`
	ExternalId                    string `json:"externalId"`
	ProductGroupId                int    `json:"productGroupId"`
	ProductCategory               string `json:"productCategory"`
	Box                           bool   `json:"box"`
	InventoryLocal                bool   `json:"inventoryLocal"`
	InventorySupportsPricing      bool   `json:"inventorySupportsPricing"`
	InventorySupportsAvailability bool   `json:"inventorySupportsAvailability"`
	// CreationDate                  int64                        `json:"creationDate"`
	LastModified                 string                       `json:"lastModified"`
	LastPublished                string                       `json:"lastPublished"`
	Published                    bool                         `json:"published"`
	Title                        string                       `json:"title"`
	Description                  string                       `json:"description"`
	Excerpt                      string                       `json:"excerpt"`
	CancellationPolicy           *CancellationPolicyDto       `json:"cancellationPolicy"`
	OverrideBarcodeFormat        bool                         `json:"overrideBarcodeFormat"`
	BarcodeType                  string                       `json:"barcodeType"`
	TimeZone                     string                       `json:"timeZone"`
	MainContactFields            []*CustomerFieldReferenceDto `json:"mainContactFields"`
	RequiredCustomerFields       []string                     `json:"requiredCustomerFields"`
	Keywords                     []string                     `json:"keywords"`
	Flags                        []string                     `json:"flags"`
	Slug                         string                       `json:"slug"`
	BaseLanguage                 string                       `json:"baseLanguage"`
	Languages                    []string                     `json:"languages"`
	PaymentCurrencies            []string                     `json:"paymentCurrencies"`
	CustomFields                 []*CustomFieldDto            `json:"customFields"`
	TagGroups                    []*TagGroupDto               `json:"tagGroups"`
	Categories                   []*CategoryDto               `json:"categories"`
	KeyPhoto                     *PhotoDto                    `json:"keyPhoto"`
	Photos                       []*PhotoDto                  `json:"photos"`
	Videos                       []*VideoDto                  `json:"videos"`
	Vendor                       *VendorDto                   `json:"vendor"`
	BoxedVendor                  *VendorDto                   `json:"boxedVendor"`
	StoredExternally             bool                         `json:"storedExternally"`
	PluginId                     string                       `json:"pluginId"`
	ReviewRating                 float32                      `json:"reviewRating"`
	ReviewCount                  int                          `json:"reviewCount"`
	ActivityType                 string                       `json:"activityType"`
	BookingType                  string                       `json:"bookingType"`
	ScheduleType                 string                       `json:"scheduleType"`
	CapacityType                 string                       `json:"capacityType"`
	PassExpiryType               string                       `json:"passExpiryType"`
	FixedPassExpiryDate          []string                     `json:"fixedPassExpiryDate"`
	MeetingType                  string                       `json:"meetingType"`
	PrivateActivity              bool                         `json:"privateActivity"`
	PassCapacity                 int                          `json:"passCapacity"`
	PassValidForDays             int                          `json:"passValidForDays"`
	PassesAvailable              int                          `json:"passesAvailable"`
	DressCode                    bool                         `json:"dressCode"`
	PassportRequired             bool                         `json:"passportRequired"`
	SupportedAccessibilityTypes  []*AccessibilityType         `json:"supportedAccessibilityTypes"`
	StartPoints                  []*Place                     `json:"startPoints"`
	BookingQuestions             []*ActivityBookingQuestion   `json:"bookingQuestions"`
	PassengerFields              []*CustomerFieldReferenceDto `json:"passengerFields"`
	Inclusions                   []string                     `json:"inclusions"`
	Included                     string                       `json:"included"`
	Exclusions                   []string                     `json:"exclusions"`
	Excluded                     string                       `json:"excluded"`
	Requirements                 string                       `json:"requirements"`
	KnowBeforeYouGoItems         []string                     `json:"knowBeforeYouGoItems"`
	Attention                    string                       `json:"attention"`
	LocationCode                 *LocationCodeDto             `json:"locationCode"`
	GooglePlace                  *GeoPlace                    `json:"googlePlace"`
	ResourceSlots                interface{}                  `json:"resourceSlots"`
	BookingCutoffMinutes         int                          `json:"bookingCutoffMinutes"`
	BookingCutoffHours           int                          `json:"bookingCutoffHours"`
	BookingCutoffDays            int                          `json:"bookingCutoffDays"`
	BookingCutoffWeeks           int                          `json:"bookingCutoffWeeks"`
	RequestDeadlineMinutes       int                          `json:"requestDeadlineMinutes"`
	RequestDeadlineHours         int                          `json:"requestDeadlineHours"`
	RequestDeadlineDays          int                          `json:"requestDeadlineDays"`
	RequestDeadlineWeeks         int                          `json:"requestDeadlineWeeks"`
	BoxedActivityId              int                          `json:"boxedActivityId"`
	ComboActivity                bool                         `json:"comboActivity"`
	ComboParts                   []*ComboPart                 `json:"comboParts"`
	TicketPerComboComponent      bool                         `json:"ticketPerComboComponent"`
	TicketComboComponents        []*ComboPart                 `json:"ticketComboComponents"`
	PickupActivityId             int                          `json:"pickupActivityId"`
	AllowCustomizedBookings      bool                         `json:"allowCustomizedBookings"`
	DayBasedAvailability         bool                         `json:"dayBasedAvailability"`
	SelectFromDayOptions         bool                         `json:"selectFromDayOptions"`
	DayOptions                   []string                     `json:"dayOptions"`
	ActivityCategories           []string                     `json:"activityCategories"`
	ActivityAttributes           []string                     `json:"activityAttributes"`
	GuidanceTypes                []*Guidance                  `json:"guidanceTypes"`
	DefaultRateId                int                          `json:"defaultRateId"`
	Rates                        []*ActivityRateDto           `json:"rates"`
	TicketPerPerson              bool                         `json:"ticketPerPerson"`
	DurationType                 string                       `json:"durationType"`
	Duration                     int                          `json:"duration"`
	DurationMinutes              int                          `json:"durationMinutes"`
	DurationHours                int                          `json:"durationHours"`
	DurationDays                 int                          `json:"durationDays"`
	DurationWeeks                int                          `json:"durationWeeks"`
	DurationText                 string                       `json:"durationText"`
	MinAge                       int                          `json:"minAge"`
	NextDefaultPrice             float32                      `json:"nextDefaultPrice"`
	NextDefaultPriceMoney        *SimpleMoney                 `json:"nextDefaultPriceMoney"`
	PickupService                bool                         `json:"pickupService"`
	PickupAllotment              bool                         `json:"pickupAllotment"`
	PickupAllotmentType          string                       `json:"pickupAllotmentType"`
	UseComponentPickupAllotments bool                         `json:"useComponentPickupAllotments"`
	PickupFlags                  []string                     `json:"pickupFlags"`
	CustomPickupAllowed          bool                         `json:"customPickupAllowed"`
	PickupMinutesBefore          int                          `json:"pickupMinutesBefore"`
	NoPickupMsg                  string                       `json:"noPickupMsg"`
	PickupTimeLocationBased      bool                         `json:"pickupTimeLocationBased"`
	PickupTimeByLocations        []interface{}                `json:"pickupTimeByLocations"`
	TicketMsg                    string                       `json:"ticketMsg"`
	ShowGlobalPickupMsg          bool                         `json:"showGlobalPickupMsg"`
	ShowNoPickupMsg              bool                         `json:"showNoPickupMsg"`
	PickupPlaceGroups            []interface{}                `json:"pickupPlaceGroups"`
	DropoffService               bool                         `json:"dropoffService"`
	DropoffFlags                 []string                     `json:"dropoffFlags"`
	CustomDropoffAllowed         bool                         `json:"customDropoffAllowed"`
	UseSameAsPickUpPlaces        bool                         `json:"useSameAsPickUpPlaces"`
	DropoffPlaceGroups           []interface{}                `json:"dropoffPlaceGroups"`
	DifficultyLevel              string                       `json:"difficultyLevel"`
	PricingCategories            []*PricingCategoryDto        `json:"pricingCategories"`
	AgendaItems                  []*AgendaItemDto             `json:"agendaItems"`
	StartTimes                   []*StartTimeDto              `json:"startTimes"`
	BookableExtras               []*BookableExtraDto          `json:"bookableExtras"`
	Route                        *ActivityRouteDto            `json:"route"`
	HasOpeningHours              bool                         `json:"hasOpeningHours"`
	DefaultOpeningHours          *OpeningHours                `json:"defaultOpeningHours"`
	SeasonalOpeningHours         []*SeasonalOpeningHours      `json:"seasonalOpeningHours"`
	DisplaySettings              *DisplaySettings             `json:"displaySettings"`
	RequestDeadline              int                          `json:"requestDeadline"`
	ActualId                     int                          `json:"actualId"`
	BookingCutoff                int                          `json:"bookingCutoff"`
	NextDefaultPriceAsText       string                       `json:"nextDefaultPriceAsText"`
	ActualVendor                 *VendorDto                   `json:"actualVendor"`
}

// availabilities
type AvailabilitiesQuery struct {
	Id             int    `json:"id"`
	Start          string `json:"start"`
	End            string `json:"end"`
	Lang           string `json:"lang"`
	Currency       string `json:"currency"`
	IncludeSoldOut bool   `json:"includeSoldOut"`
}
type AvailabilitiesResposne struct {
	Result []*Availability `json:"availabilities"`
	Error  error           `json:"error"`
}

// price list
type PriceListQuery struct {
	Id       int    `json:"id"`
	Currency string `json:"currency"`
}
type PriceListResponse struct {
	Result *ActivityPriceListDto `json:"activityPriceListDto"`
	Error  error                 `json:"error"`
}

// pickup places
type PickupPlacesQuery struct {
	Id       int    `json:"id"`
	Currency string `json:"currency"`
	Language string `json:"lang"`
}
type PickupPlacesResponse struct {
	Result *ActivityPlacesDto `json:"activityPlacesDto"`
	Error  error              `json:"error"`
}

// get cart
type GetCartQuery struct {
	SessionId string `json:"sessionId"`
}
type GetCartResponse struct {
	Result *ShoppingCart `json:"shoppingCart"`
	Error  error         `json:"error"`
}

//Cart-add activity

type CartAddActivityRequest struct {
	SessionId string                  `json:"sessionId"`
	Body      *ActivityBookingRequest `json:"body"`
}

type CartAddActivityResponse struct {
	Result *ShoppingCart `json:"shoppingCart"`
	Error  error         `json:"error"`
}

// get checkout options
type GetCheckoutOptionsQuery struct {
	SessionId string `json:"sessionId"`
}

type GetCheckoutOptionsResponse struct {
	Result *Checkout `json:"checkout"`
	Error  error     `json:"error"`
}

// cancel booking
type CancelBookingRequest struct {
	ConfirmationCode string         `json:"confirmationCode"`
	Body             *CancelBooking `json:"body"`
}

type CancelBookingResponse struct {
	Fields  interface{} `json:"fields"`
	Message string      `json:"message"`
	Error   error       `json:"error"`
}

//get booking status

type GetBookingStatusQuery struct {
	Id       string `json:"id"`
	Currency string `json:"currency"`
	Language string `json:"lang"`
}

type GetBookingStatusResponse struct {
	Result *BookingDetailsDto `json:"bookingDetailsDto"`
	Error  error              `json:"error"`
}

// checkout submit(from cart)
type CheckoutSubmitRequest struct {
	Body *CheckoutRequest `json:"checkoutRequest"`
}

type CheckoutSubmitResponse struct {
	Result *CheckoutResponse `json:"checkoutResponse"`
	Error  error             `json:"error"`
}

// reserve booking, Reserve the booking for the guest (before payment)
type ReserveBookingRequest struct {
	SessionId         string                        `json:"sessionId"`
	Currency          string                        `json:"currency"`
	PaymentParameters string                        `json:"paymentParameters"`
	Body              *BookingReservationRequestDto `json:"body"`
}

type ReserveBookingResponse struct {
	Result *BookingDetailsDto `json:"bookingDetailsDto"`
	Error  error              `json:"error"`
}

// reserve, pay
type ReservePayConfirmBookingRequest struct {
	SessionId                string                        `json:"sessionId"`
	Currency                 string                        `json:"currency"`
	SendCustomerNotification bool                          `json:"sendCustomerNotification"`
	Body                     *BookingReservationRequestDto `json:"body"`
}

type ReservePayConfirmBookingResponse struct {
	Result *BookingDetailsDto `json:"bookingDetailsDto"`
	Error  error              `json:"error"`
}

// confirm a booking after payment
type ConfirmBookingRequest struct {
	ConfirmationCode         string                  `json:"confirmationCode"`
	Currency                 string                  `json:"currency"`
	Lang                     string                  `json:"lang"`
	SendCustomerNotification bool                    `json:"sendCustomerNotification"`
	Body                     *BookingConfirmationDto `json:"body"`
}

type ConfirmBookingResponse struct {
	Result *BookingDetailsDto `json:"bookingDetailsDto"`
	Error  error              `json:"error"`
}

//--------------------------------

type EditParticipantAction struct {
	Type                     string                `json:"type"`
	ActivityBookingId        int                   `json:"activityBookingId"`
	PricingCategoryBookingId int                   `json:"pricingCategoryBookingId"`
	PricingCategoryBooking   *PriceCategoryBooking `json:"pricingCategoryBooking"`
}

type PriceCategoryBooking struct {
	PassengerInfo *PassengerInfo `json:"passengerInfo"`
	Age           int            `json:"age"`
}

type CheckoutRequest struct {
	CheckoutOption string                `json:"checkoutOption"`
	PaymentMethod  string                `json:"paymentMethod"`
	Source         string                `json:"source"`
	ShoppingCart   *ShoppingCartCheckout `json:"shoppingCart"`
	// DirectBooking                 *BookingRequest       `json:"directBooking"`
	SendNotificationToMainContact bool                `json:"sendNotificationToMainContact"`
	ShowPricesInNotification      bool                `json:"showPricesInNotification"`
	Amount                        float32             `json:"amount"`
	Currency                      string              `json:"currency"`
	PaymentToken                  *TokenCharge        `json:"paymentToken,omitempty"`
	PaymentCard                   *CardCharge         `json:"paymentCard,omitempty"`
	TransactionDetails            *TransactionDetails `json:"transactionDetails,omitempty"`
	SuccessUrl                    string              `json:"successUrl"`
	ErrorUrl                      string              `json:"errorUrl"`
	CancelUrl                     string              `json:"cancelUrl"`
	AcceptDccQuote                bool                `json:"acceptDccQuote"`
	ProviderPaymentParameters     interface{}         `json:"providerPaymentParameters,omitempty"`
	CardPaymentProviderAnswers    []*AnswerDto        `json:"cardPaymentProviderAnswers,omitempty"`
	CheckoutOptionAnswers         []*AnswerDto        `json:"checkoutOptionAnswers,omitempty"`
	AffiliateCode                 string              `json:"affiliateCode"`
}

type ShoppingCartCheckout struct {
	Uuid                      string             `json:"uuid"`
	ExternalBookingReference  string             `json:"externalBookingReference,omitempty"`
	ExternalBookingEntityName string             `json:"externalBookingEntityName,omitempty"`
	ExternalBookingEntityCode string             `json:"externalBookingEntityCode,omitempty"`
	BookingAnswers            *BookingAnswersDto `json:"bookingAnswers"`
}

type BookingAnswersDto struct {
	MainContactDetails []*AnswerDto                 `json:"mainContactDetails"`
	ActivityBookings   []*ActivityBookingAnswersDto `json:"activityBookings"`
	// AccommodationBookings []*AccommodationBookingAnswersDto `json:"accommodationBookings"`
	// RentalBookings        []*RentalBookingAnswersDto        `json:"rentalBookings"`
	// TransportBookings     []*TransportBookingAnswersDto     `json:"transportBookings"`
}
type ActivityBookingAnswersDto struct {
	ActivityId     int                    `json:"activityId"`
	RateId         int                    `json:"rateId"`
	Pickup         bool                   `json:"pickup"`
	PickupPlaceId  int                    `json:"pickupPlaceId"`
	Dropoff        bool                   `json:"dropoff"`
	DropoffPlaceId int                    `json:"dropoffPlaceId"`
	StartTimeId    int                    `json:"startTimeId"`
	Date           string                 `json:"date"`
	Answers        []*AnswerDto           `json:"answers"`
	PickupAnswers  []*AnswerDto           `json:"pickupAnswers"`
	DropoffAnswers []*AnswerDto           `json:"dropoffAnswers"`
	BookingId      int                    `json:"bookingId"`
	Passengers     []*PassengerAnswersDto `json:"passengers"`
}

type PassengerAnswersDto struct {
	PricingCategoryId int                `json:"pricingCategoryId"`
	PassengerDetails  []*AnswerDto       `json:"passengerDetails"`
	Answers           []*AnswerDto       `json:"answers"`
	BookingId         int                `json:"bookingId"`
	Extras            []*ExtraAnswersDto `json:"extras"`
}
type AccommodationBookingAnswersDto struct {
	AccommodationId int               `json:"accommodationId"`
	Answers         []*AnswerDto      `json:"answers"`
	BookingId       int               `json:"bookingId"`
	Rooms           []*RoomAnswersDto `json:"rooms"`
}

type RoomAnswersDto struct {
	RoomTypeId int                 `json:"roomTypeId"`
	Answers    []*AnswerDto        `json:"answers"`
	Guests     []*PersonAnswersDto `json:"guests"`
	BookingId  int                 `json:"bookingId"`
	Extras     []*ExtraAnswersDto  `json:"extras"`
}

type RentalBookingAnswersDto struct {
	RentalId  int               `json:"rentalId"`
	Answers   []*AnswerDto      `json:"answers"`
	BookingId int               `json:"bookingId"`
	Items     []*ItemAnswersDto `json:"items"`
}

type ItemAnswersDto struct {
	ItemTypeId int                 `json:"itemTypeId"`
	Answers    []*AnswerDto        `json:"answers"`
	People     []*PersonAnswersDto `json:"people"`
	BookingId  int                 `json:"bookingId"`
	Extras     []*ExtraAnswersDto  `json:"extras"`
}

type TransportBookingAnswersDto struct {
	BookingId      int                    `json:"bookingId"`
	RouteId        int                    `json:"routeId"`
	Answers        []*AnswerDto           `json:"answers"`
	pickupAnswers  []*AnswerDto           `json:"pickupAnswers"`
	DropoffAnswers []*AnswerDto           `json:"dropoffAnswers"`
	Passengers     []*PassengerAnswersDto `json:"passengers"`
}

type BookingRequest struct {
	MainContactDetails        []*AnswerDto                   `json:"mainContactDetails"`
	ActivityBookings          []*ActivityBookingRequest      `json:"activityBookings"`
	AccommodationBookings     []*AccommodationBookingRequest `json:"accommodationBookings"`
	RentalBookings            []*RentalBookingRequest        `json:"rentalBookings"`
	ExternalBookingReference  string                         `json:"externalBookingReference"`
	ExternalBookingEntityName string                         `json:"externalBookingEntityName"`
	ExternalBookingEntityCode string                         `json:"externalBookingEntityCode"`
	Labels                    []string                       `json:"labels"`
	PromoCode                 string                         `json:"promoCode"`
	GiftCardCode              string                         `json:"giftCardCode"`
}

type AccommodationBookingRequest struct {
	AccommodationId int                   `json:"accommodationId"`
	Answers         []*AnswerDto          `json:"answers"`
	TravelType      string                `json:"travelType"`
	Note            string                `json:"note"`
	Rooms           []*RoomBookingRequest `json:"rooms"`
}

type RoomBookingRequest struct {
	RoomTypeId        int                    `json:"roomTypeId"`
	Answers           []*AnswerDto           `json:"answers"`
	Guests            []*PersonAnswersDto    `json:"guests"`
	RoomRateId        int                    `json:"roomRateId"`
	RoomId            int                    `json:"roomId"`
	ExternalReference string                 `json:"externalReference"`
	CheckInDate       string                 `json:"checkInDate"`
	CheckOutDate      string                 `json:"checkOutDate"`
	Adults            int                    `json:"adults"`
	Children          int                    `json:"children"`
	Infants           int                    `json:"infants"`
	Extras            []*ExtraBookingRequest `json:"extras"`
}

type PersonAnswersDto struct {
	details []*AnswerDto `json:"details"`
}

type ExtraAnswersDto struct {
	ExtraId   int          `json:"extraId"`
	Answers   []*AnswerDto `json:"answers"`
	BookingId int          `json:"bookingId"`
}

type RentalBookingRequest struct {
	RentalId           int                   `json:"rentalId"`
	Answers            []*AnswerDto          `json:"answers"`
	PickupDateAndTime  string                `json:"pickupDateAndTime"`
	DropoffDateAndTime string                `json:"dropoffDateAndTime"`
	PickupPlaceId      int                   `json:"pickupPlaceId"`
	DropoffPlaceId     int                   `json:"dropoffPlaceId"`
	Note               string                `json:"note"`
	Items              []*ItemBookingRequest `json:"items"`
}

type ItemBookingRequest struct {
	ItemTypeId int                    `json:"itemTypeId"`
	Answers    []*AnswerDto           `json:"answers"`
	People     []*PersonAnswersDto    `json:"people"`
	Quantity   int                    `json:"quantity"`
	Extras     []*ExtraBookingRequest `json:"extras"`
}

type TokenCharge struct {
	Token string `json:"token"`
}

type CardCharge struct {
	Name        string `json:"name"`
	CardNumber  string `json:"cardNumber"`
	ExpiryMonth int    `json:"expiryMonth"`
	ExpiryYear  int    `json:"expiryYear"`
	Cvc         string `json:"cvc"`
}

type TransactionDetails struct {
	TransactionDate string `json:"transactionDate"`
	TransactionId   string `json:"transactionId"`
	CardBrand       string `json:"cardBrand"`
	Last4           string `json:"last4"`
}

type ApiResponse struct {
	Fields  interface{} `json:"fields"`
	Message string      `json:"message"`
}

type CancelBooking struct {
	Note   string `json:"note"`
	Notify bool   `json:"notify"`
	Refund bool   `json:"refund "`
}

type Checkout struct {
	Options   []*CheckoutOption    `json:"options"`
	Questions *BookingQuestionsDto `json:"questions"`
}

type CheckoutOption struct {
	Type                      string                      `json:"type"` //???????type (string, optional) = ['AGENT_AFFILIATE', 'AGENT_CUSTOMER', 'AGENT_RESELLER', 'CUSTOMER_FULL_PAYMENT', 'CUSTOMER_PARTIAL_PAYMENT', 'CUSTOMER_NO_PAYMENT'],
	Label                     string                      `json:"label"`
	Questions                 []*QuestionSpecificationDto `json:"questions"`
	Amount                    float32                     `json:"amount"`
	Currency                  string                      `json:"currency"`
	FormattedAmount           string                      `json:"formattedAmount"`
	PartialPayment            bool                        `json:"partialPayment"`
	MinPartialAmount          float32                     `json:"minPartialAmount"`
	FormattedMinPartialAmount string                      `json:"formattedMinPartialAmount"`
	Invoice                   *CustomerInvoiceDto         `json:"invoice"`
	PaymentMethods            *PaymentMethods             `json:"paymentMethods"`
}

type BookingQuestionsDto struct {
	MainContactDetails    []*QuestionSpecificationDto         `json:"mainContactDetails"`
	ActivityBookings      []*ActivityBookingQuestionsDto      `json:"activityBookings"`
	AccommodationBookings []*AccommodationBookingQuestionsDto `json:"accommodationBookings"`
	RentalBookings        []*RentalBookingQuestionsDto        `json:"rentalBookings"`
	TransportBookings     []*TransportBookingQuestionsDto     `json:"transportBookings"`
}

type QuestionSpecificationDto struct {
	QuestionId        string             `json:"questionId"`
	QuestionCode      string             `json:"questionCode"`
	Label             string             `json:"label"`
	Help              string             `json:"help"`
	Placeholder       string             `json:"placeholder"`
	Required          bool               `json:"required"`
	DefaultValue      string             `json:"defaultValue"`
	DataType          string             `json:"dataType"`
	DataFormat        string             `json:"dataFormat"`
	Pattern           string             `json:"pattern"`
	Flags             []string           `json:"flags"`
	SelectFromOptions bool               `json:"selectFromOptions"`
	SelectMultiple    bool               `json:"selectMultiple"`
	AnswerOptions     []*AnswerOptionDto `json:"answerOptions"`
	Answers           []string           `json:"answers"`
	OriginalQuestion  string             `json:"originalQuestion"`
}

type PaymentMethods struct {
	AllowedMethods []string             `json:"allowedMethods"`
	CardProvider   *CardPaymentProvider `json:"cardProvider"`
}

type ActivityBookingQuestionsDto struct {
	BookingId        int                         `json:"bookingId"`
	ActivityId       int                         `json:"activityId"`
	ActivityTitle    string                      `json:"activityTitle"`
	Questions        []*QuestionSpecificationDto `json:"questions"`
	Passengers       []*PassengerQuestionsDto    `json:"passengers"`
	PickupQuestions  []*QuestionSpecificationDto `json:"pickupQuestions"`
	DropoffQuestions []*QuestionSpecificationDto `json:"dropoffQuestions"`
}

type AccommodationBookingQuestionsDto struct {
	BookingId          int                         `json:"bookingId"`
	AccommodationId    int                         `json:"accommodationId"`
	AccommodationTitle string                      `json:"accommodationTitle"`
	Questions          []*QuestionSpecificationDto `json:"questions"`
	Rooms              []*RoomQuestionsDto         `json:"rooms"`
}

type RentalBookingQuestionsDto struct {
	BookingId   int                         `json:"bookingId"`
	RentalId    int                         `json:"rentalId"`
	RentalTitle string                      `json:"rentalTitle"`
	Questions   []*QuestionSpecificationDto `json:"questions"`
	Items       []*ItemQuestionsDto         `json:"items"`
}

type TransportBookingQuestionsDto struct {
	BookingId        int                         `json:"bookingId"`
	RouteId          int                         `json:"routeId"`
	RouteTitle       string                      `json:"routeTitle"`
	Questions        []*QuestionSpecificationDto `json:"questions"`
	Passengers       []*PassengerQuestionsDto    `json:"passengers"`
	PickupQuestions  []*QuestionSpecificationDto `json:"pickupQuestions"`
	DropoffQuestions []*QuestionSpecificationDto `json:"dropoffQuestions"`
}

type AnswerOptionDto struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type CardPaymentProvider struct {
	Title        string                      `json:"title"`
	Description  string                      `json:"description"`
	Logo         string                      `json:"logo"`
	ProviderId   string                      `json:"providerId"`
	ProviderType string                      `json:"providerType"`
	Uti          string                      `json:"uti"`
	Token        string                      `json:"token"`
	Questions    []*QuestionSpecificationDto `json:"questions"`
}

type PassengerQuestionsDto struct {
	BookingId            int                         `json:"bookingId"`
	PricingCategoryId    int                         `json:"pricingCategoryId"`
	PricingCategoryTitle string                      `json:"pricingCategoryTitle"`
	PassengerDetails     []*QuestionSpecificationDto `json:"passengerDetails"`
	Questions            []*QuestionSpecificationDto `json:"questions"`
	Extras               []*ExtraQuestionsDto        `json:"extras"`
}

type RoomQuestionsDto struct {
	BookingId     int                         `json:"bookingId"`
	RoomTypeId    int                         `json:"roomTypeId"`
	RoomTypeTitle string                      `json:"roomTypeTitle"`
	RoomRateTitle string                      `json:"roomRateTitle"`
	StartDate     string                      `json:"startDate"`
	EndDate       string                      `json:"endDate"`
	Questions     []*QuestionSpecificationDto `json:"questions"`
	Guests        []*PersonQuestionsDto       `json:"guests"`
	Extras        []*ExtraQuestionsDto        `json:"extras"`
}

type ItemQuestionsDto struct {
	BookingId     int                         `json:"bookingId"`
	ItemTypeId    int                         `json:"itemTypeId"`
	ItemTypeTitle string                      `json:"itemTypeTitle"`
	Questions     []*QuestionSpecificationDto `json:"questions"`
	People        []*PersonQuestionsDto       `json:"people"`
	Extras        []*ExtraQuestionsDto        `json:"extras"`
}

type ExtraQuestionsDto struct {
	BookingId  int                         `json:"bookingId"`
	ExtraId    int                         `json:"extraId"`
	ExtraTitle string                      `json:"questions"`
	Questions  []*QuestionSpecificationDto `json:"questions"`
}

type PersonQuestionsDto struct {
	PersonId int                         `json:"personId"`
	Details  []*QuestionSpecificationDto `json:"details"`
}

type ActivityBookingRequest struct {
	ActivityId         int                        `json:"activityId"`
	Answers            []*AnswerDto               `json:"answers,omitempty"`
	PickupAnswers      []*AnswerDto               `json:"pickupAnswers,omitempty"`
	DropoffAnswers     []*AnswerDto               `json:"dropoffAnswers,omitempty"`
	RateId             int                        `json:"rateId"`
	StartTimeId        int                        `json:"startTimeId"`
	Date               string                     `json:"date"`
	Pickup             bool                       `json:"pickup"`
	PickupPlaceId      int                        `json:"pickupPlaceId"`
	PickupDescription  string                     `json:"pickupDescription"`
	Dropoff            bool                       `json:"dropoff"`
	DropoffPlaceId     int                        `json:"dropoffPlaceId"`
	DropoffDescription string                     `json:"dropoffDescription"`
	CheckedIn          bool                       `json:"checkedIn"`
	Note               string                     `json:"note"`
	Customized         bool                       `json:"customized"`
	CustomizedTime     string                     `json:"customizedTime"`
	CustomizedPrice    float32                    `json:"customizedPrice"`
	Passengers         []*PassengerBookingRequest `json:"passengers"`
}

type AnswerDto struct {
	QuestionId    string             `json:"questionId"`
	Values        []string           `json:"values"`
	Label         string             `json:"label"`
	DataType      string             `json:"dataType"`
	Required      bool               `json:"required"`
	DataFormat    string             `json:"dataFormat"`
	Default       bool               `json:"default"`
	AnswerOptions []*AnswerOptionDto `json:"answerOptions"`
}

type PassengerBookingRequest struct {
	PricingCategoryId int                    `json:"pricingCategoryId,omitempty"`
	PassengerDetails  []*AnswerDto           `json:"passengerDetails,omitempty"`
	Answers           []*AnswerDto           `json:"answers,omitempty"`
	Extras            []*ExtraBookingRequest `json:"extras,omitempty"`
}

type ExtraBookingRequest struct {
	ExtraId  int          `json:"extraId"`
	Answers  []*AnswerDto `json:"answers"`
	Quantity int          `json:"quantity"`
}

type CheckoutResponse struct {
	Booking         *BookingDetailsDto `json:"booking"`
	BookingHash     string             `json:"bookingHash"`
	TravelDocuments *TravelDocuments   `json:"travelDocuments"`
}

type RedirectRequest struct {
	Url        string              `json:"url"`
	Method     string              `json:"method"`
	Parameters []*NameValuePairDto `json:"parameters"`
}

type NameValuePairDto struct {
	Name  string `json:"name"`
	Value string `json:value`
}

type DccQuoteDto struct {
	Currency         string  `json:"currency"`
	Amount           float32 `json:"amount"`
	ExchangeRate     float32 `json:"exchangeRate"`
	Markup           float32 `json:"markup"`
	MarkupPercentage float32 `json:"markupPercentage"`
	Fee              float32 `json:"fee"`
	Message          string  `json:"message"`
	FormattedAmount  string  `json:"formattedAmount"`
}

type AgentInvoiceDto struct {
	Issuer               *ItemDto             `json:"issuer"`
	Recipient            *ItemDto             `json:"recipient"`
	Id                   int                  `json:"id"`
	IssueDate            int64                `json:"issueDate"`
	Currency             string               `json:"currency"`
	IncludedAppliedTaxes []*AppliedTaxDto     `json:"includedAppliedTaxes"`
	ExcludedAppliedTaxes []*AppliedTaxDto     `json:"excludedAppliedTaxes"`
	LineItems            []*CustomLineItemDto `json:"lineItems"`
}

type TravelDocuments struct {
	Invoice              string             `json:"invoice"`
	ActivityTickets      []*TicketReference `json:"activityTickets"`
	AccommodationTickets []*TicketReference `json:"accommodationTickets"`
	RentalTickets        []*TicketReference `json:"rentalTickets"`
	TransportTickets     []*TicketReference `json:"transportTickets"`
}

type TicketReference struct {
	BookingId               int    `json:"bookingId"`
	ProductTitle            string `json:"productTitle"`
	ProductConfirmationCode string `json:"productConfirmationCode"`
	Ticket                  string `json:"ticket"`
}

type VendorRoleEnum struct {
	// string = ['CONTENT_EDITOR', 'INVENTORY', 'PRICING', 'CONTRACTS', 'USER_MANAGER', 'FINANCE', 'DISTRIBUTION', 'SALES', 'SALES_MANAGER', 'INTEGRATION_MANAGER', 'SUPPLIER_MANAGER', 'TRANSLATOR', 'DRIVER', 'GUIDE']
}

type InclusionExclusionType struct {
	// string: Activity Inclusions/Exclusions. = ['ENTRY_OR_ADMISSION_FEE', 'FUEL_SURCHARGE', 'LANDING_AND_FACILITY_FEES', 'PARKING_FEES', 'ENTRY_TAX', 'DEPARTURE_TAX', 'NATIONAL_PARK_ENTRANCE_FEE', 'GOODS_AND_SERVICES_TAX', 'TIP_OR_GRATUITY', 'FOOD_AND_DRINKS', 'WIFI', 'BUS_FARE']
}

type inline_model_13 struct {
	Country           string    `json:"country"`
	CountryCode       string    `json:"countryCode"`
	City              string    `json:"city"`
	CityCode          string    `json:"cityCode"`
	GeoLocationCenter *GeoPoint `json:"geoLocationCenter"`
}

type inline_model_14 struct {
	Id    int `json:"id"`
	Count int `json:"count"`
}

type inline_model_15 struct {
	Amount   float32 `json:"amount"`
	Currency string  `json:"currency"`
}

type inline_model_16 struct {
	PlaceId        int `json:"placeId"`
	MinBeforeStart int `json:"minBeforeStart"`
}

type inline_model_17 struct {
	ShowPickupPlaces           bool              `json:"showPickupPlaces"`
	ShowRouteMap               bool              `json:"showRouteMap"`
	SelectRateBasedOnStartTime bool              `json:"selectRateBasedOnStartTime"`
	CustomFields               []*CustomFieldDto `json:"customFields"`
}

type inline_model struct {
	Value int    `json:"value"`
	Label string `json:"label"`
}

type inline_model_0 struct {
	Value int    `json:"value"`
	Label string `json:"label"`
}

type inline_model_1 struct {
	Value int    `json:"value"`
	Label string `json:"label"`
}

type inline_model_24 struct {
	id          int     `json:"id"`
	created     []int   `json:"created"`
	title       string  `json:"title"`
	percentage  float32 `json:"percentage"`
	compounding bool    `json:"compounding"`
}

type ActivityPlacesDto struct {
	DropoffPlaces []*PickupPlaceDto `json:"dropoffPlaces"`
	PickupPlaces  []*PickupPlaceDto `json:"pickupPlaces"`
}

type ShoppingCart struct {
	ActivityBookings            []*ActivityBookingDto `json:"activityBookings"`
	CustomerUUID                string                `json:"customerUUID"`
	Harbour                     *HarbourDto           `json:"harbour"`
	LastAccessDate              int64                 `json:"lastAccessDate"`
	SessionId                   string                `json:"sessionId"`
	Size                        int                   `json:"size"`
	TotalPrice                  float32               `json:"totalPrice"`
	OriginTotalPrice            float32               `json:"originTotalPrice"`
	TotalPriceInInvoiceCurrency float32               `json:"totalPriceInInvoiceCurrency"`
	Vessel                      *VesselDto            `json:"vessel"`
	Commission                  float32               `json:"commission"`
}

type ActivityBookingDto struct {
	Activity                  *ProductInfoDto                      `json:"activity"`
	ActivityPrice             float32                              `json:"activityPrice"`
	BookingStatus             string                               `json:"bookingStatus"`
	CreationDate              int64                                `json:"creationDate"`
	CustomerUuid              string                               `json:"customerUuid"`
	Date                      int64                                `json:"date"`
	Dropoff                   bool                                 `json:"dropoff"`
	DropoffPlace              *PickupPlaceDto                      `json:"dropoffPlace"`
	DropoffPlaceDescription   string                               `json:"dropoffPlaceDescription"`
	DropoffPrice              float32                              `json:"dropoffPrice"`
	ExtraBookings             []*ExtraBookingDto                   `json:"extraBookings"`
	ExtrasPrice               float32                              `json:"extrasPrice"`
	Flexible                  bool                                 `json:"alexible"`
	Id                        int                                  `json:"id"`
	IncludedOnCustomerInvoice bool                                 `json:"includedOnCustomerInvoice"`
	LastModifiedDate          int64                                `json:"lastModifiedDate"`
	MaxBookableCount          int                                  `json:"maxBookableCount"`
	Pickup                    bool                                 `json:"pickup"`
	Rate                      *ActivityRateDto                     `json:"rate"`
	PickupPlace               *PickupPlaceDto                      `json:"pickupPlace"`
	PickupPlaceDescription    string                               `json:"pickupPlaceDescription"`
	PickupPlaceRoomNumber     string                               `json:"pickupPlaceRoomNumber"`
	PickupPrice               float32                              `json:"pickupPrice"`
	PricingCategoryBookings   []*ActivityPricingCategoryBookingDto `json:"pricingCategoryBookings"`
	ProductCategory           string                               `json:"productCategory"`
	ProductConfirmationCode   string                               `json:"productConfirmationCode"`
	SelectedFlexDayOption     string                               `json:"selectedFlexDayOption"`
	StartTime                 *StartTimeDto                        `json:"startTime"`
	TotalPrice                float32                              `json:"totalPrice"`
	UnlimitedAvailability     bool                                 `json:"unlimitedAvailability"`
	Vendor                    *VendorDto                           `json:"vendor"`
}

type ExtraBookingDto struct {
	Answers          []*BookingAnswerWithIdDto `json:"answers"`
	Description      string                    `json:"description"`
	Extra            *BookingItemInfoDto       `json:"extra"`
	Free             bool                      `json:"free"`
	Id               int                       `json:"id"`
	Included         bool                      `json:"included"`
	PricingType      string                    `json:"pricingType"`
	PricingTypeLabel string                    `json:"pricingTypeLabel"`
	UnitCount        int                       `json:"unitCount"`
}

type BookingItemInfoDto struct {
	Flags []string `json:"flags"`
	Id    int      `json:"id"`
	Price float32  `json:"price"`
	Title string   `json:"title"`
}

type LocationFilters struct {
	GeoBoundingBoxFilter   *GeoBoundingBoxFilter   `json:"geoBoundingBoxFilter"`
	GeoDistanceFilter      *GeoDistanceFilter      `json:"geoDistanceFilter"`
	GeoDistanceRangeFilter *GeoDistanceRangeFilter `json:"geoDistanceRangeFilter"`
	GeoPolygonFilter       *GeoPolygonFilter       `json:"geoPolygonFilter"`
}
type FacetFilter struct {
	Excluded bool     `json:"excluded"`
	Name     string   `json:"name"`
	Values   []string `json:"values"`
	Country  []string `json:"countries"`
}
type TextFilter struct {
	Operator         string `json:"operator"`
	SearchExternalId bool   `json:"searchExternalId"`
	SearchFullText   bool   `json:"searchFullText"`
	SearchKeywords   bool   `json:"searchKeywords"`
	SearchTitle      bool   `json:"searchTitle"`
	Text             string `json:"text"`
	Wildcard         bool   `json:"wildcard"`
}
type GeoBoundingBoxFilter struct {
	BottomRight *GeoPoint `json:"bottomRight"`
	TopLeft     *GeoPoint `json:"topLeft"`
}
type GeoDistanceFilter struct {
	Center   *GeoPoint `json:"center"`
	Distance string    `json:"distance"`
}
type GeoDistanceRangeFilter struct {
	Center       *GeoPoint `json:"center"`
	FromDistance string    `json:"fromDistance"`
	IncludeLower bool      `json:"includeLower"`
	IncludeUpper bool      `json:"includeUpper"`
	ToDistance   string    `json:"toDistance"`
}
type GeoPolygonFilter struct {
	Points []*GeoPoint `json:"points"`
}
type GeoPoint struct {
	Lat float32 `json:"lat"`
	Lng float32 `json:"lng"`
}

type ActivitySearchResponse struct {
	Error  error             `json:"error"`
	Result *SearchResultsDto `json:"result"`
}

// search result
type SearchResultsDto struct {
	Items []*SearchResultItem `json:"items"`
	// TagFacets  []*TermsFacetDto    `json:"tagFacets"`
	// TagFilters []*TermFilter `json:"tagFilters"`
	TermFacets *TermFacets `json:"termFacets"`
	// TookInMillis int                 `json:"tookInMillis"`
	TotalHits int  `json:"totalHits"`
	HasMore   bool `json:"hasMore,omitempty"`
}

type CommonEntry struct {
	Name              string   `json:"name"`
	Title             string   `json:"title"`
	Entries           []*Entry `json:"entries"`
	Flags             []string `json:"flags"`
	MultipleSelection bool     `json:"multipleSelection"`
	SortedEntries     []*Entry `json:"sortedEntries"`
}

type Entry struct {
	Title string   `json:"title"`
	Term  string   `json:"term"`
	Count int      `json:"count"`
	Flags []string `json:"flags"`
	Other string   `json:"other"`
}

type TermFacets struct {
	Difficulty         *CommonEntry `json:"difficulty"`
	Country            *CommonEntry `json:"country"`
	City               *CommonEntry `json:"city"`
	Supplier           *CommonEntry `json:"supplier"`
	ActivityAttributes *CommonEntry `json:"activityAttributes"`
	GuidanceLanguages  *CommonEntry `json:"guidanceLanguages"`
	ActivityType       *CommonEntry `json:"activityType"`
	ActivityCategories *CommonEntry `json:"activityCategories"`
}

type Fields struct {
	DurationHours            int           `json:"durationHours"`
	DurationWeeks            int           `json:"durationWeeks"`
	DurationText             string        `json:"durationText"`
	ComboComponentsInventory interface{}   `json:"comboComponentsInventory"`
	CutoffReferenceMinute    int           `json:"cutoffReferenceMinute"`
	BookingCutoffDays        int           `json:"bookingCutoffDays"`
	DayOptions               []interface{} `json:"dayOptions"`
	MeetingType              string        `json:"meetingType"`
	DurationDays             int           `json:"durationDays"`
	DurationMinutes          int           `json:"durationMinutes"`
	DayBasedAvailability     bool          `json:"dayBasedAvailability"`
	BookingCutoffMinutes     int           `json:"bookingCutoffMinutes"`
	CutoffType               string        `json:"cutoffType"`
	CutoffReferenceHour      int           `json:"cutoffReferenceHour"`
	SelectFromDayOptions     bool          `json:"selectFromDayOptions"`
	ComboComponents          []interface{} `json:"comboComponents"`
	BookingCutoffHour        int           `json:"bookingCutoffHour"`
	ComboActivity            bool          `json:"comboActivity"`
	BookingCutoffWeeks       int           `json:"bookingCutoffWeeks"`
}

type SearchResultItem struct {
	BaseLanguage      string            `json:"baseLanguage"`
	Box               bool              `json:"box"`
	BoxedProductId    int               `json:"boxedProductId"`
	BoxedSupplierId   int               `json:"boxedSupplierId"`
	CustomFields      []*CustomFieldDto `json:"customFields"`
	Excerpt           string            `json:"excerpt"`
	ExternalId        string            `json:"externalId"`
	Fields            *Fields           `json:"fields"`
	Flags             []string          `json:"flags"`
	Id                string            `json:"id"`
	KeyPhoto          *PhotoDto         `json:"keyPhoto"`
	Keywords          []string          `json:"keywords"`
	Languages         []string          `json:"languages"`
	Location          *LocationDto      `json:"location"`
	LocationCode      *LocationCodeDto  `json:"locationCode"`
	PaymentCurrencies []string          `json:"paymentCurrencies"`
	Photos            []*PhotoDto       `json:"photos"`
	Places            []*PlaceDto       `json:"places"`
	Price             float32           `json:"price"`
	PricePerPerson    float32           `json:"pricePerPerson"`
	OriginPrice       float32           `json:"originPrice"`
	ProductGroupId    int               `json:"productGroupId"`
	Slug              string            `json:"slug"`
	Summary           string            `json:"summary"`
	Title             string            `json:"title"`
	Vendor            *ItemDto          `json:"vendor"`
	Videos            []*VideoDto       `json:"videos"`

	CommissionableTotal float32 `json:"commissionable_total"`
	Commission          float32 `json:"-"`
	LoyaltyPoints       float32 `json:"loyaltyPoints"`
}

type TermsFacetDto struct {
	Entries       []*TermsFacetEntryDto `json:"entries"`
	Flags         []string              `json:"flags"`
	Name          string                `json:"name"`
	SortedEntries []*TermsFacetEntryDto `json:"sortedEntries"`
	Title         string                `json:"title"`
}

type TermFilter struct {
	Excluded   bool   `json:"excluded"`
	FacetName  string `json:"facetName"`
	GroupTitle string `json:"groupTitle"`
	Title      string `json:"title"`
	Value      string `json:"value"`
}

type CustomFieldDto struct {
	Type         string   `json:"type"`
	Flags        []string `json:"flags"`
	Code         string   `json:"code"`
	Title        string   `json:"title"`
	InputFieldId int      `json:"inputFieldId"`
	Value        string   `json:"value"`
}

type PhotoDto struct {
	Id            int                `json:"id"`
	OriginalUrl   string             `json:"originalUrl"`
	Description   string             `json:"description"`
	AlternateText string             `json:"alternateText"`
	Height        string             `json:"height"`
	Width         string             `json:"width"`
	Flags         []string           `json:"flags"`
	Derived       []*DerivedPhotoDto `json:"derived"`
	FileName      string             `json:"fileName"`
}

type LocationDto struct {
	Address      string  `json:"address"`
	City         string  `json:"city"`
	CountryCode  string  `json:"countryCode"`
	PostCode     string  `json:"postCode"`
	Latitude     float32 `json:"latitude"`
	Longitude    float32 `json:"longitude"`
	ZoomLevel    int     `json:"zoomLevel"`
	Origin       string  `json:"origin"`
	OriginId     string  `json:"originId"`
	WholeAddress string  `json:"wholeAddress"`
}

type LocationCodeDto struct {
	Coordinates      string `json:"coordinates"`
	Country          string `json:"country"`
	Date             int    `json:"date"`
	Function         string `json:"function"`
	Iata             string `json:"iata"`
	Id               int    `json:"id"`
	Location         string `json:"location"`
	Name             string `json:"name"`
	NameWoDiacritics string `json:"nameWoDiacritics"`
	RecentChange     string `json:"recentChange"`
	Remarks          string `json:"remarks"`
	Status           string `json:"status"`
	Subdivision      string `json:"subdivision"`
}

type PlaceDto struct {
	Id       int          `json:"id"`
	Location *LocationDto `json:"location"`
	Title    string       `json:"title"`
}

type ItemDto struct {
	ExternalId string   `json:"externalId"`
	Flags      []string `json:"flags"`
	Id         int      `json:"id"`
	Title      string   `json:"title"`
}

type VideoDto struct {
	Id                int    `json:"id"`
	Title             string `json:"title"`
	SourceUrl         string `json:"sourceUrl"`
	ThumbnailUrl      string `json:"thumbnailUrl"`
	PreviewUrl        string `json:"previewUrl"`
	Html              string `json:"html"`
	ProviderName      string `json:"providerName"`
	CleanPreviewUrl   string `json:"cleanPreviewUrl"`
	CleanThumbnailUrl string `json:"cleanThumbnailUrl"`
}

type TermsFacetEntryDto struct {
	Count int      `json:"count"`
	Flags []string `json:"flags"`
	Term  string   `json:"term"`
	Title string   `json:"title"`
}

type DerivedPhotoDto struct {
	Name     string `json:"name"`
	Url      string `json:"url"`
	CleanUrl string `json:"cleanUrl"`
}

type ActivityDetailResposne struct {
	Result *ActivityDto `json:"result"`
	Error  error        `json:"error"`
}

type BookingConfirmationDto struct {
	ExternalBookingReference  string              `json:"externalBookingReference"`
	ExternalBookingEntityName string              `json:"externalBookingEntityName"`
	ExternalBookingEntityCode string              `json:"externalBookingEntityCode"`
	BookingFields             []*BookingFieldDto  `json:"bookingFields"`
	Payment                   *CustomerPaymentDto `json:"payment"`
}

type BookingDetailsDto struct {
	CreationDate              int64                        `json:"creationDate"`
	BookingId                 int                          `json:"bookingId"`
	Language                  string                       `json:"language"`
	ConfirmationCode          string                       `json:"confirmationCode"`
	ExternalBookingReference  string                       `json:"externalBookingReference"`
	ExternalBookingEntityName string                       `json:"externalBookingEntityName"`
	ExternalBookingEntityCode string                       `json:"externalBookingEntityCode"`
	Status                    string                       `json:"status"` // ['CART', 'REQUESTED', 'RESERVED', 'CONFIRMED', 'TIMEOUT', 'ABORTED', 'CANCELLED', 'ERROR', 'ARRIVED', 'NO_SHOW', 'REJECTED'],
	Currency                  string                       `json:"currency"`
	TotalPrice                float32                      `json:"totalPrice"`
	TotalPaid                 float32                      `json:"totalPaid"`
	TotalDue                  float32                      `json:"totalDue"`
	TotalPriceConverted       float32                      `json:"totalPriceConverted"`
	PaymentProviderDetails    *PaymentProviderDetailsDto   `json:"paymentProviderDetails"`
	Customer                  *CustomerDto                 `json:"customer"`
	Invoice                   *CustomerInvoiceDto          `json:"invoice"`
	AgentInvoice              *AgentInvoiceDto             `json:"agentInvoice"`
	CustomerPayments          []*CustomerPaymentDto        `json:"customerPayments"`
	ExtranetUser              *ExtranetUserDto             `json:"extranetUser"`
	PaymentType               string                       `json:"paymentType"` // ['PAID_IN_FULL', 'DEPOSIT', 'FREE', 'NOT_PAID', 'OVERPAID', 'REFUND', 'INVOICED', 'GIFT_CARD'],
	Affiliate                 *AffiliateDto                `json:"affiliate"`
	Vessel                    *VesselDto                   `json:"vessel"`
	Harbour                   *HarbourDto                  `json:"harbour"`
	Agent                     *BookingAgentWithLinksDto    `json:"agent"`
	Seller                    *VendorDto                   `json:"seller"`
	BookingChannel            *BookingChannelDto           `json:"bookingChannel"`
	SystemConfig              *IntegratedSystemConfigDto   `json:"systemConfig"`
	ActivityBookings          []*ActivityBookingDetailsDto `json:"activityBookings"`
	BookingFields             []*BookingFieldDto           `json:"bookingFields"`
}

type PaymentProviderDetailsDto struct {
	Url              string                  `json:"url"`
	SupportedMethods []string                `json:"supportedMethods"`
	Parameters       []*PaymentProviderParam `json:"parameters"`
}

type CustomerDto struct {
	Address                   string                  `json:"address"`
	ContactDetailsHidden      bool                    `json:"contactDetailsHidden"`
	ContactDetailsHiddenUntil string                  `json:"contactDetailsHiddenUntil"`
	Country                   string                  `json:"country"`
	Created                   string                  `json:"created"`
	Credentials               *CustomerCredentialsDto `json:"credentials"`
	DateOfBirth               int64                   `json:"dateOfBirth"`
	Email                     string                  `json:"email"`
	FirstName                 string                  `json:"firstName"`
	Id                        int                     `json:"id"`
	Language                  string                  `json:"language"`
	LastName                  string                  `json:"lastName"`
	Nationality               string                  `json:"nationality"`
	Organization              string                  `json:"organization"`
	PassportExpMonth          string                  `json:"passportExpMonth"`
	PassportExpYear           string                  `json:"passportExpYear"`
	PassportId                string                  `json:"passportId"`
	PhoneNumber               string                  `json:"phoneNumber"`
	PhoneNumberCountryCode    string                  `json:"phoneNumberCountryCode"`
	Place                     string                  `json:"place"`
	PostCode                  string                  `json:"postCode"`
	Sex                       string                  `json:"sex"`
	State                     string                  `json:"state"`
	Uuid                      string                  `json:"uuid"`
}

type CustomerInvoiceDto struct {
	Currency                string                `json:"currency"`
	CustomLineItems         []*CustomLineItemDto  `json:"customLineItems"`
	ExcludedAppliedTaxes    []*AppliedTaxDto      `json:"excludedAppliedTaxes"`
	ExcludedTaxes           bool                  `json:"excludedTaxes"`
	Free                    bool                  `json:"free"`
	Id                      int                   `json:"id"`
	IncludedAppliedTaxes    []*AppliedTaxDto      `json:"includedAppliedTaxes"`
	IncludedTaxes           bool                  `json:"includedTaxes"`
	InvoiceNumber           string                `json:"invoiceNumber"`
	IssueDate               int64                 `json:"issueDate"`
	Issuer                  *ItemDto              `json:"issuer"`
	IssuerName              string                `json:"issuerName"`
	LodgingTaxes            []*AppliedTaxDto      `json:"lodgingTaxes"`
	PaidAmountAsMoney       Money                 `json:"paidAmountAsMoney"`
	PaidAmountAsText        string                `json:"paidAmountAsText"`
	ProductInvoices         []*ProductInvoiceDto  `json:"productInvoices"`
	Payments                []*CustomerPaymentDto `json:"payments"`
	Recipient               *CustomerDto          `json:"recipient"`
	RecipientName           string                `json:"recipientName"`
	RemainingAmountAsMoney  *Money                `json:"remainingAmountAsMoney"`
	RemainingAmountAsText   string                `json:"remainingAmountAsText"`
	TotalAsMoney            *Money                `json:"totalAsMoney"`
	TotalAsText             string                `json:"totalAsText"`
	TotalDiscountAsMoney    *Money                `json:"totalDiscountAsMoney"`
	TotalDiscountedAsMoney  *Money                `json:"totalDiscountedAsMoney"`
	TotalDiscountedAsText   string                `json:"totalDiscountedAsText"`
	TotalDueAsMoney         *Money                `json:"totalDueAsMoney"`
	TotalDueAsText          string                `json:"totalDueAsText"`
	TotalExcludedTaxAsMoney *Money                `json:"totalExcludedTaxAsMoney"`
	TotalExcludedTaxAsText  string                `json:"totalExcludedTaxAsText"`
	TotalIncludedTaxAsMoney *Money                `json:"totalIncludedTaxAsMoney"`
	TotalIncludedTaxAsText  string                `json:"totalIncludedTaxAsText"`
	TotalTaxAsMoney         *Money                `json:"totalTaxAsMoney"`
	TotalTaxAsText          string                `json:"totalTaxAsText"`
}

type ExtranetUserDto struct {
	Agent                    *agent   `json:"agent"`
	CreationDate             string   `json:"creationDate"`
	FirstName                string   `json:"firstName"`
	FullNameShort            string   `json:"fullNameShort"`
	Id                       int      `json:"id"`
	LastLoginDate            string   `json:"lastLoginDate"`
	LastName                 string   `json:"lastName"`
	Password                 string   `json:"password"`
	Role                     string   `json:"role"` //['VENDOR', 'BOOKING_AGENT', 'ADMIN'],
	TermsOfServiceAgreedDate string   `json:"termsOfServiceAgreedDate"`
	Username                 string   `json:"username"`
	VendorRoles              []string `json:"vendorRoles"` //['CONTENT_EDITOR', 'INVENTORY', 'PRICING', 'CONTRACTS', 'USER_MANAGER', 'FINANCE', 'DISTRIBUTION', 'SALES', 'SALES_MANAGER', 'INTEGRATION_MANAGER', 'SUPPLIER_MANAGER', 'TRANSLATOR', 'DRIVER', 'GUIDE']
}

type AffiliateDto struct {
	Id           int      `json:"id"`
	IdNumber     string   `json:"idNumber"`
	ExternalId   string   `json:"externalId"`
	Title        string   `json:"title"`
	TrackingCode string   `json:"trackingCode"`
	Flags        []string `json:"flags"`
}

type VesselDto struct {
	Affiliate *affiliate     `json:"affiliate"`
	Flags     []string       `json:"flags"`
	Id        int            `json:"id"`
	Stopovers []*StopoverDto `json:"stopovers"`
	Title     string         `json:"title"`
}

type HarbourDto struct {
	Flags         []string        `json:"flags"`
	Id            int             `json:"id"`
	PickupPlace   *PickupPlaceDto `json:"pickupPlace"`
	ProductListId int             `json:"productListId"`
	Title         string          `json:"title"`
}

type BookingAgentWithLinksDto struct {
	Id                      int                          `json:"id"`
	IdNumber                string                       `json:"idNumber"`
	LinkedExternalCustomers []*LinkedExternalCustomerDto `json:"linkedExternalCustomers"`
	ReferenceCode           string                       `json:"referenceCode"`
	Title                   string                       `json:"title"`
}

type BookingChannelDto struct {
	Id                    int       `json:"id"`
	ExternalId            string    `json:"externalId"`
	Uuid                  string    `json:"uuid"`
	Title                 string    `json:"title"`
	Backend               bool      `json:"backend"`
	OverrideVoucherHeader bool      `json:"overrideVoucherHeader"`
	VoucherName           string    `json:"voucherName"`
	VoucherPhoneNumber    string    `json:"voucherPhoneNumber"`
	VoucherEmailAddress   string    `json:"voucherEmailAddress"`
	VoucherLogoStyle      string    `json:"voucherLogoStyle"`
	VoucherWebsite        string    `json:"voucherWebsite"`
	VoucherLogo           *PhotoDto `json:"voucherLogo"`
	Flags                 []string  `json:"flags"`
}

type IntegratedSystemConfigDto struct {
	Id         int    `json:"id"`
	SystemType string `json:"systemType"`
	Title      string `json:"title"`
}

type ActivityBookingDetailsDto struct {
	Activity                  *ActivityDto                         `json:"activity"`
	AffiliateCommission       float32                              `json:"affiliateCommission"`
	Agent                     *BookingAgentWithLinksDto            `json:"agent"`
	AgentCommission           float32                              `json:"agentCommission"`
	Answers                   []*BookingAnswerDto                  `json:"answers"`
	Barcode                   *BarcodeValueDto                     `json:"barcode"`
	BookedDropoffPricingType  string                               `json:"bookedDropoffPricingType"` // ['FREE', 'PER_BOOKING', 'PER_PERSON'],
	BookedPickupPricingType   string                               `json:"bookedPickupPricingType"`  // ['FREE', 'PER_BOOKING', 'PER_PERSON'],
	BookedPricingCategories   []*PricingCategoryDto                `json:"bookedPricingCategories"`
	BoxBooking                bool                                 `json:"boxBooking"`
	BoxProduct                *ProductInfoDto                      `json:"boxProduct"`
	CancelNote                string                               `json:"cancelNote"`
	CancellationDate          int64                                `json:"cancellationDate"`
	CancelledBy               string                               `json:"cancelledBy"`
	ComboChildBookings        []*ProductBookingBasicsDto           `json:"comboChildBookings"`
	ComboParentBooking        *ProductBookingBasicsDto             `json:"comboParentBooking"`
	ConfirmationCode          string                               `json:"confirmationCode"`
	Customized                bool                                 `json:"customized"`
	Date                      int64                                `json:"date"`
	DiscountAmount            float32                              `json:"discountAmount"`
	DiscountPercentage        float32                              `json:"discountPercentage"`
	Dropoff                   bool                                 `json:"dropoff"`
	DropoffPlace              *PickupPlaceDto                      `json:"dropoffPlace"`
	DropoffPlaceDescription   string                               `json:"dropoffPlaceDescription"`
	LinksToExternalProducts   []*IntegratedSystemProductLinkDto    `json:"linksToExternalProducts"`
	Extras                    []*ExtraBookingDetailsDto            `json:"extras"`
	BookingFields             []*BookingFieldDto                   `json:"bookingFields"`
	SupplierContractFlags     []string                             `json:"supplierContractFlags"`
	SellerContractFlags       []string                             `json:"sellerContractFlags"`
	Flexible                  bool                                 `json:"flexible"`
	Id                        int                                  `json:"bookingId"`
	IncludedOnCustomerInvoice bool                                 `json:"includedOnCustomerInvoice"`
	Invoice                   *ProductInvoiceDto                   `json:"invoice"`
	Notes                     []*bookingNote                       `json:"notes"`
	PaidType                  string                               `json:"paidType"` //['PAID_IN_FULL', 'DEPOSIT', 'FREE', 'NOT_PAID', 'OVERPAID', 'REFUND', 'INVOICED', 'GIFT_CARD'],
	ParentBooking             *BookingDetailsDto                   `json:"parentBooking"`
	ParentBookingId           int                                  `json:"parentBookingId"`
	Pickup                    bool                                 `json:"pickup"`
	PickupPlace               *PickupPlaceDto                      `json:"pickupPlace"`
	PickupPlaceDescription    string                               `json:"pickupPlaceDescription"`
	PickupPlaceRoomNumber     string                               `json:"pickupPlaceRoomNumber"`
	PickupTime                string                               `json:"pickupTime"`
	PriceWithDiscount         float32                              `json:"priceWithDiscount"`
	PricingCategoryBookings   []*ActivityPricingCategoryBookingDto `json:"pricingCategoryBookings"`
	Product                   *ProductInfoDto                      `json:"product"`
	ProductConfirmationCode   string                               `json:"productConfirmationCode"`
	QuantityByPricingCategory interface{}                          `json:"quantityByPricingCategory"`
	SavedAmount               float32                              `json:"savedAmount"`
	SelectedFlexDayOption     string                               `json:"selectedFlexDayOption"`
	Seller                    *VendorWithLinksDto                  `json:"seller"`
	SellerCommission          float32                              `json:"sellerCommission"`
	StartTime                 string                               `json:"startTime"`
	StartTimeId               int                                  `json:"startTimeId"`
	Status                    string                               `json:"status"` //['CART', 'REQUESTED', 'RESERVED', 'CONFIRMED', 'TIMEOUT', 'ABORTED', 'CANCELLED', 'ERROR', 'ARRIVED', 'NO_SHOW', 'REJECTED'],
	Supplier                  *VendorWithLinksDto                  `json:"supplier"`
	TotalParticipants         int                                  `json:"totalParticipants"`
	TotalPrice                float32                              `json:"totalPrice"`
}

type RouteBookingDetailsDto struct {
	AffiliateCommission       float32                           `json:"affiliateCommission"`
	Agent                     *BookingAgentWithLinksDto         `json:"agent"`
	AgentCommission           float32                           `json:"agentCommission"`
	Answers                   []*BookingAnswerDto               `json:"answers"`
	Barcode                   *BarcodeValueDto                  `json:"barcode"`
	BoxBooking                bool                              `json:"boxBooking"`
	BoxProduct                *ProductInfoDto                   `json:"boxProduct"`
	CancelNote                string                            `json:"cancelNote"`
	CancellationDate          string                            `json:"cancellationDate"`
	CancelledBy               string                            `json:"cancelledBy"`
	ConfirmationCode          string                            `json:"confirmationCode"`
	Date                      string                            `json:"date"`
	DiscountAmount            float32                           `json:"discountAmount"`
	DiscountPercentage        float32                           `json:"discountPercentage"`
	LinksToExternalProducts   []*IntegratedSystemProductLinkDto `json:"linksToExternalProducts"`
	SupplierContractFlags     []string                          `json:"supplierContractFlags"`
	SellerContractFlags       []string                          `json:"sellerContractFlags"`
	Flexible                  bool                              `json:"flexible"`
	Id                        int                               `json:"id"`
	IncludedOnCustomerInvoice bool                              `json:"includedOnCustomerInvoice"`
	Invoice                   *ProductInvoiceDto                `json:"invoice"`
	LegBookings               []*RouteLegBookingDto             `json:"legBookings"`
	Notes                     []*bookingNote                    `json:"notes"`
	PaidType                  string                            `json:"paidType"` //['PAID_IN_FULL', 'DEPOSIT', 'FREE', 'NOT_PAID', 'OVERPAID', 'REFUND', 'INVOICED', 'GIFT_CARD'],
	ParentBooking             *BookingDetailsDto                `json:"parentBooking"`
	ParentBookingId           int                               `json:"parentBookingId"`
	PassengerBookings         []*RoutePassengerBookingDto       `json:"passengerBookings"`
	PassengerSpecifications   []*RouteBookingLineItemSpecDto    `json:"passengerSpecifications"`
	PriceWithDiscount         float32                           `json:"priceWithDiscount"`
	Product                   *ProductInfoDto                   `json:"product"`
	ProductConfirmationCode   string                            `json:"productConfirmationCode"`
	ReturnBooking             *RouteBookingDetailsDto           `json:"returnBooking"`
	Route                     *RouteDto                         `json:"route"`
	SavedAmount               float32                           `json:"savedAmount"`
	Seller                    *VendorWithLinksDto               `json:"seller"`
	SellerCommission          float32                           `json:"sellerCommission"`
	Status                    string                            `json:"status"` //['CART', 'REQUESTED', 'RESERVED', 'CONFIRMED', 'TIMEOUT', 'ABORTED', 'CANCELLED', 'ERROR', 'ARRIVED', 'NO_SHOW', 'REJECTED'],
	Supplier                  *VendorWithLinksDto               `json:"supplier"`
	TotalPrice                float32                           `json:"totalPrice"`
}

type BookingFieldDto struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type PaymentProviderParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type CustomerCredentialsDto struct {
	Username string `json:"username"`
}

type CustomLineItemDto struct {
	CalculatedDiscount     float32 `json:"calculatedDiscount"`
	Currency               string  `json:"currency"`
	CustomDiscount         float32 `json:"customDiscount"`
	Discount               float32 `json:"discount"`
	Id                     int     `json:"id"`
	LineItemType           string  `json:"lineItemType"` //['BOOKING_FEE', 'CUSTOM_PRICE', 'DISCOUNT', 'OTHER'],
	Quantity               int     `json:"quantity"`
	Tax                    *TaxDto `json:"tax"`
	TaxAmount              float32 `json:"taxAmount"`
	TaxAsMoney             *Money  `json:"taxAsMoney"`
	TaxAsText              string  `json:"taxAsText"`
	Title                  string  `json:"title"`
	Total                  float32 `json:"total"`
	TotalAsMoney           *Money  `json:"totalAsMoney"`
	TotalAsText            string  `json:"totalAsText"`
	TotalDiscounted        float32 `json:"totalDiscounted"`
	TotalDiscountedAsMoney *Money  `json:"totalDiscountedAsMoney"`
	TotalDiscountedAsText  string  `json:"totalDiscountedAsText"`
	TotalDue               float32 `json:"totalDue"`
	TotalDueAsMoney        *Money  `json:"totalDueAsMoney"`
	TotalDueAsText         string  `json:"totalDueAsText"`
	UnitPrice              float32 `json:"unitPrice"`
	UnitPriceAsMoney       *Money  `json:"unitPriceAsMoney"`
	UnitPriceAsText        string  `json:"unitPriceAsText"`
	UnitPriceDate          uint64  `json:"unitPriceDate"`
}

type AppliedTaxDto struct {
	Currency   string  `json:"currency"`
	Tax        float32 `json:"tax"`
	TaxAsMoney *Money  `json:"taxAsMoney"`
	TaxAsText  string  `json:"taxAsText"`
	Title      string  `json:"title"`
}

type ProductInvoiceDto struct {
	Currency                string                       `json:"currency"`
	CustomLineItems         []*CustomLineItemDto         `json:"customLineItems"`
	Dates                   string                       `json:"dates"`
	ExcludedAppliedTaxes    []*AppliedTaxDto             `json:"excludedAppliedTaxes"`
	ExcludedTaxes           bool                         `json:"excludedTaxes"`
	Free                    bool                         `json:"free"`
	Id                      int                          `json:"id"`
	IncludedAppliedTaxes    []*AppliedTaxDto             `json:"includedAppliedTaxes"`
	IncludedTaxes           bool                         `json:"includedTaxes"`
	IssueDate               int64                        `json:"issueDate"`
	LineItems               []*ProductInvoiceLineItemDto `json:"lineItems"`
	LodgingTax              *AppliedTaxDto               `json:"lodgingTax"`
	Product                 *ItemDto                     `json:"product"`
	ProductBookingId        int                          `json:"productBookingId"`
	ProductCategory         string                       `json:"productCategory"` //['ACCOMMODATION', 'ACTIVITIES', 'CAR_RENTALS', 'TRANSPORT'],
	ProductConfirmationCode string                       `json:"productConfirmationCode"`
	TotalAsMoney            *Money                       `json:"totalAsMoney"`
	TotalAsText             string                       `json:"totalAsText"`
	TotalDiscountAsMoney    *Money                       `json:"totalDiscountAsMoney"`
	TotalDiscountedAsMoney  *Money                       `json:"totalDiscountedAsMoney"`
	TotalDiscountedAsText   string                       `json:"totalDiscountedAsText"`
	TotalDueAsMoney         *Money                       `json:"totalDueAsMoney"`
	TotalDueAsText          string                       `json:"totalDueAsText"`
	TotalExcludedTaxAsMoney *Money                       `json:"totalExcludedTaxAsMoney"`
	TotalExcludedTaxAsText  string                       `json:"totalExcludedTaxAsText"`
	TotalIncludedTaxAsMoney *Money                       `json:"totalIncludedTaxAsMoney"`
	TotalIncludedTaxAsText  string                       `json:"totalIncludedTaxAsText"`
	TotalTaxAsMoney         *Money                       `json:"totalTaxAsMoney"`
	TotalTaxAsText          string                       `json:"totalTaxAsText"`
}

type agent struct {
	Id            int    `json:"id"`
	IdNumber      string `json:"idNumber"`
	ReferenceCode string `json:"referenceCode"`
	Title         string `json:"title"`
}
type affiliate struct {
	ExternalId   string   `json:"externalId"`
	Flags        []string `json:"flags"`
	Id           int      `json:"id"`
	IdNumber     string   `json:"idNumber"`
	Title        string   `json:"title"`
	TrackingCode string   `json:"trackingCode"`
}

type StopoverDto struct {
	ArrivalDate   string `json:"arrivalDate"`
	DepartureDate string `json:"departureDate"`
	HarbourId     int    `json:"harbourId"`
	Id            int    `json:"id"`
}

type PickupPlaceDto struct {
	AskForRoomNumber bool         `json:"askForRoomNumber"`
	ExternalId       string       `json:"externalId"`
	Flags            []string     `json:"flags"`
	Id               int          `json:"id"`
	Location         *LocationDto `json:"location"`
	Title            string       `json:"title"`
	Type             string       `json:"type"` //['AIRPORT', 'PORT', 'STATION', 'ACCOMMODATION', 'OTHER']
}

type LinkedExternalCustomerDto struct {
	ExternalCustomerId    string   `json:"externalCustomerId"`
	ExternalCustomerTitle string   `json:"externalCustomerTitle"`
	ExternalDepartmentId  string   `json:"externalDepartmentId"`
	Flags                 []string `json:"flags"`
	SystemConfigId        int      `json:"systemConfigId"`
	SystemType            string   `json:"systemType"`
}

type AccommodationDto struct {
	ActualVendor         *VendorDto             `json:"actualVendor"`
	ActualId             int                    `json:"actualId"`
	BaseLanguage         string                 `json:"baseLanguage"`
	BookableExtras       []*BookableExtraDto    `json:"bookableExtras"`
	Box                  bool                   `json:"box"`
	BoxedAccommodationId int                    `json:"boxedAccommodationId"`
	BoxedVendor          *VendorDto             `json:"boxedVendor"`
	Categories           []*CategoryDto         `json:"categories"`
	CheckInHour          int                    `json:"checkInHour"`
	CheckInMinute        int                    `json:"checkInMinute"`
	CheckOutHour         int                    `json:"checkOutHour"`
	CheckOutMinute       int                    `json:"checkOutMinute"`
	PaymentCurrencies    []string               `json:"paymentCurrencies"`
	CustomFields         []*CustomFieldDto      `json:"customFields"`
	Description          string                 `json:"description"`
	Excerpt              string                 `json:"excerpt"`
	ExternalId           string                 `json:"externalId"`
	Flags                []string               `json:"flags"`
	Id                   int                    `json:"id"`
	KeyPhoto             PhotoDto               `json:"keyPhoto"`
	Keywords             []string               `json:"keywords"`
	Languages            []string               `json:"languages"`
	LastPublished        string                 `json:"lastPublished"`
	Location             *LocationDto           `json:"location"`
	Photos               []*PhotoDto            `json:"photos"`
	ProductCategory      string                 `json:"productCategory"`
	ProductGroupId       int                    `json:"productGroupId"` // //The id of commission group which is assigned to this product (set in Pricing/Commission group). ,
	Rating               int                    `json:"rating"`
	RoomTypes            []*RoomTypeDto         `json:"roomTypes"`
	Slug                 string                 `json:"slug"`
	TagGroups            []*TagGroupDto         `json:"tagGroups"`
	Title                string                 `json:"title"`
	Vendor               *VendorDto             `json:"vendor"`
	Videos               []*VideoDto            `json:"videos"`
	CancellationPolicy   *CancellationPolicyDto `json:"cancellationPolicy"`
	BarcodeType          string                 `json:"barcodeType"` //['QR_CODE', 'CODE_128', 'PDF_417', 'DATA_MATRIX', 'AZTEC'],
	TimeZone             string                 `json:"timeZone"`
	StoredExternally     bool                   `json:"storedExternally"`
}

type AllotmentDto struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}

type BarcodeValueDto struct {
	Value       string `json:"value"`
	OfflineCode string `json:"offlineCode"`
	BarcodeType string `json:"barcodeType"` //['QR_CODE', 'CODE_128', 'PDF_417', 'DATA_MATRIX', 'AZTEC']
}

type ProductInfoDto struct {
	ExternalId string     `json:"externalId"`
	Flags      []string   `json:"flags"`
	Id         int        `json:"id"`
	KeyPhoto   *PhotoDto  `json:"keyPhoto"`
	Price      float32    `json:"price"`
	Slug       string     `json:"slug"`
	Title      string     `json:"title"`
	Vendor     *VendorDto `json:"vendor"`
}

type IntegratedSystemProductLinkDto struct {
	ExternalProductId    string   `json:"externalProductId"`
	ExternalProductTitle string   `json:"externalProductTitle"`
	Flags                []string `json:"flags"`
	SystemConfigId       int      `json:"systemConfigId"`
}

type bookingNote struct {
	Author             string `json:"author"`
	Body               string `json:"body"`
	Created            string `json:"created"`
	OwnerId            int    `json:"ownerId"`
	Recipient          string `json:"recipient"`
	SentAsEmail        bool   `json:"sentAsEmail"`
	Subject            string `json:"subject"`
	Type               string `json:"type"` //['GENERAL', 'FINANCE', 'OPERATIONS'],
	VoucherAttached    bool   `json:"voucherAttached"`
	VoucherPricesShown bool   `json:"voucherPricesShown"`
}

type RoomBookingDetailsDto struct {
	Adults        int                       `json:"adults"`
	Children      int                       `json:"children"`
	EndDate       string                    `json:"endDate"`
	Extras        []*ExtraBookingDetailsDto `json:"extras"`
	BookingFields []*BookingFieldDto        `json:"bookingFields"`
	Guests        []*CustomerDto            `json:"guests"`
	Id            int                       `json:"id"`
	Infants       int                       `json:"infants"`
	NightCount    int                       `json:"nightCount"`
	RoomRate      *RoomRateDto              `json:"roomRate"`
	RoomType      *LightweightRoomTypeDto   `json:"roomType"`
	StartDate     string                    `json:"startDate"`
	Status        string                    `json:"status"` //['RESERVED', 'CHECKED_IN', 'CHECKED_OUT', 'NO_SHOW']
}

type VendorWithLinksDto struct {
	CurrencyCode             string                       `json:"currencyCode"`
	EmailAddress             string                       `json:"emailAddress"`
	Id                       int                          `json:"id"`
	InvoiceIdNumber          string                       `json:"invoiceIdNumber"`
	LinkedExternalCustomers  []*LinkedExternalCustomerDto `json:"linkedExternalCustomers"`
	Logo                     *PhotoDto                    `json:"logo"`
	LogoStyle                string                       `json:"logoStyle"`
	PhoneNumber              string                       `json:"phoneNumber"`
	ShowAgentDetailsOnTicket bool                         `json:"showAgentDetailsOnTicket"`
	ShowInvoiceIdOnTicket    bool                         `json:"showInvoiceIdOnTicket"`
	ShowPaymentsOnInvoice    bool                         `json:"showPaymentsOnInvoice"`
	Title                    string                       `json:"title"`
	Website                  string                       `json:"website"`
}

type CarBookingDetailsDto struct {
	Answers       []*BookingAnswerDto       `json:"answers"`
	CarType       *CarTypeDto               `json:"carType"`
	DayCount      int                       `json:"dayCount"`
	Extras        []*ExtraBookingDetailsDto `json:"extras"`
	BookingFields []*BookingFieldDto        `json:"bookingFields"`
	Id            int                       `json:"id"`
	UnitCount     int                       `json:"unitCount"`
}

type CarRentalDto struct {
	ActualVendor             *VendorDto              `json:"actualVendor"`
	BaseLanguage             string                  `json:"baseLanguage"`
	BookableExtras           []*BookableExtraDto     `json:"bookableExtras"`
	Box                      bool                    `json:"box"`
	BoxedVendor              *VendorDto              `json:"boxedVendor"`
	CarTypes                 []*CarTypeDto           `json:"carTypes"`
	Categories               []*CategoryDto          `json:"categories"`
	PaymentCurrencies        []string                `json:"paymentCurrencies"`
	CustomFields             []*CustomFieldDto       `json:"customFields"`
	DefaultDropoffHour       int                     `json:"defaultDropoffHour"`
	DefaultDropoffLocationId int                     `json:"defaultDropoffLocationId"`
	DefaultDropoffMinute     int                     `json:"defaultDropoffMinute"`
	DefaultPickupHour        int                     `json:"defaultPickupHour"`
	DefaultPickupLocationId  int                     `json:"defaultPickupLocationId"`
	DefaultPickupMinute      int                     `json:"defaultPickupMinute"`
	Description              string                  `json:"description"`
	DropoffLocations         []*CarRentalLocationDto `json:"dropoffLocations"`
	Excerpt                  string                  `json:"excerpt"`
	ExternalId               string                  `json:"externalId"`
	Flags                    []string                `json:"flags"`
	Id                       int                     `json:"id"`
	KeyPhoto                 *PhotoDto               `json:"keyPhoto"`
	Keywords                 []string                `json:"keywords"`
	Languages                []string                `json:"languages"`
	LastPublished            string                  `json:"lastPublished"`
	Photos                   []*PhotoDto             `json:"photos"`
	PickupLocations          []*CarRentalLocationDto `json:"pickupLocations"`
	PricingMode              string                  `json:"pricingMode"` //['USE_PRICE_OF_FIRST_UNIT_FOR_ALL', 'CALCULATE_EACH_UNIT'],
	ProductCategory          string                  `json:"productCategory"`
	ProductGroupId           int                     `json:"productGroupId"` // //The id of commission group which is assigned to this product (set in Pricing/Commission group). ,
	Slug                     string                  `json:"slug"`
	TagGroups                []*TagGroupDto          `json:"tagGroups"`
	Title                    string                  `json:"title"`
	Vendor                   *VendorDto              `json:"vendor"`
	Videos                   []*VideoDto             `json:"videos"`
	CancellationPolicy       *CancellationPolicyDto  `json:"cancellationPolicy"`
	BarcodeType              string                  `json:"barcodeType"` //['QR_CODE', 'CODE_128', 'PDF_417', 'DATA_MATRIX', 'AZTEC'],
	TimeZone                 string                  `json:"timeZone"`
	StoredExternally         bool                    `json:"storedExternally"`
}

type CarRentalLocationDto struct {
	AllDay                   bool         `json:"allDay"`
	ClosingHour              int          `json:"closingHour"`
	Flags                    []string     `json:"flags"`
	Id                       int          `json:"id"`
	Location                 *LocationDto `json:"location"`
	OpeningHour              int          `json:"openingHour"`
	PriceForDropoff          float32      `json:"priceForDropoff"`
	PriceForPickup           float32      `json:"priceForPickup"`
	PriceForPickupAndDropoff float32      `json:"priceForPickupAndDropoff"`
	Title                    string       `json:"title"`
}

type ProductBookingBasicsDto struct {
	Id                      int             `json:"id"`
	Product                 *ProductInfoDto `json:"product"`
	ProductConfirmationCode string          `json:"productConfirmationCode"`
}

type ExtraBookingDetailsDto struct {
	Answers        []*BookingAnswerWithIdDto `json:"answers"`
	BookableExtra  *BookableExtraDto         `json:"bookableExtra"`
	Extra          *BookableExtraDto         `json:"extra"`
	GroupedAnswers []*BookingAnswerGroupDto  `json:"groupedAnswers"`
	Id             int                       `json:"id"`
	UnitCount      int                       `json:"unitCount"`
}

type ActivityPricingCategoryBookingDto struct {
	Answers            []*BookingAnswerDto       `json:"answers"`
	Barcode            *BarcodeValueDto          `json:"barcode"`
	BookedDropoffPrice float32                   `json:"bookedDropoffPrice"`
	BookedPickupPrice  float32                   `json:"bookedPickupPrice"`
	BookedPrice        float32                   `json:"bookedPrice"`
	BookedTitle        string                    `json:"bookedTitle"`
	Extras             []*ExtraBookingDetailsDto `json:"extras"`
	Flags              []string                  `json:"flags"`
	Id                 int                       `json:"id"`
	PricingCategory    *PricingCategoryDto       `json:"pricingCategory"`
	PricingCategoryId  int                       `json:"pricingCategoryId"`
	PassengerInfo      *PassengerInfo            `json:"passengerInfo"`
}

type PassengerInfo struct {
	Id                     int    `json:"id"`
	Email                  string `json:"email"`
	Title                  string `json:"title"`
	FirstName              string `json:"firstName"`
	LastName               string `json:"lastName"`
	PassportId             string `json:"passportId"`
	PassportExpDay         string `json:"passportExpDay"`
	PassportExpMonth       string `json:"passportExpMonth"`
	PassportExpYear        string `json:"passportExpYear"`
	DateOfBirth            int64  `json:"dateOfBirth"`
	Nationality            string `json:"nationality"`
	PhoneNumber            string `json:"phoneNumber"`
	PhoneNumberCountryCode string `json:"phoneNumberCountryCode"`
	Address                string `json:"address"`
	PostCode               string `json:"postCode"`
	State                  string `json:"state"`
	Country                string `json:"country"`
	Organization           string `json:"organization"`
}

type RouteLegBookingDto struct {
	Date              string            `json:"date"`
	Departure         *RouteScheduleDto `json:"departure"`
	DropoffPlaceId    int               `json:"dropoffPlaceId"`
	DropoffPlaceTitle string            `json:"dropoffPlaceTitle"`
	Id                int               `json:"id"`
	Leg               *RouteLegDto      `json:"leg"`
	Peak              bool              `json:"peak"`
	PickupPlaceId     int               `json:"pickupPlaceId"`
	PickupPlaceTitle  string            `json:"pickupPlaceTitle"`
}

type RoutePassengerBookingDto struct {
	Id              int                 `json:"id"`
	PricingCategory *PricingCategoryDto `json:"pricingCategory"`
	Barcode         *BarcodeValueDto    `json:"barcode"`
}

type RouteBookingLineItemSpecDto struct {
	PricePerPassenger float32             `json:"pricePerPassenger"`
	PricingCategory   *PricingCategoryDto `json:"pricingCategory"`
	Quantity          int                 `json:"quantity"`
	TotalPrice        float32             `json:"totalPrice"`
}

type RouteDto struct {
	ActualVendor            *VendorDto                `json:"actualVendor"`
	AvailabilityExpressions []*availabilityExpression `json:"availabilityExpressions"`
	BaseLanguage            string                    `json:"baseLanguage"`
	Box                     bool                      `json:"box"`
	BoxedVendor             *VendorDto                `json:"boxedVendor"`
	Categories              []*CategoryDto            `json:"categories"`
	Closures                []*availabilityClosure    `json:"closures"`
	PaymentCurrencies       []string                  `json:"paymentCurrencies"`
	CustomFields            []*CustomFieldDto         `json:"customFields"`
	DefaultDestStationId    int                       `json:"defaultDestStationId"`
	DefaultSourceStationId  int                       `json:"defaultSourceStationId"`
	Description             string                    `json:"description"`
	EndStationIds           []int                     `json:"endStationIds"`
	Excerpt                 string                    `json:"excerpt"`
	ExternalId              string                    `json:"externalId"`
	Flag                    []string                  `json:"flag"`
	FlexibleTickets         bool                      `json:"flexibleTickets"`
	Id                      int                       `json:"id"`
	KeyPhoto                *PhotoDto                 `json:"keyPhoto"`
	Keywords                []string                  `json:"keywords"`
	Languages               []string                  `json:"languages"`
	LastPublished           string                    `json:"lastPublished"`
	Legs                    []*RouteLegDto            `json:"legs"`
	PeakPricing             bool                      `json:"peakPricing"`
	Photos                  []*PhotoDto               `json:"photos"`
	PricingCategories       []*PricingCategoryDto     `json:"pricingCategories"`
	ProductCategory         string                    `json:"productCategory"`
	ProductGroupId          int                       `json:"productGroupId"` //The id of commission group which is assigned to this product (set in Pricing/Commission group). ,
	ReturnPricing           bool                      `json:"returnPricing"`
	Slug                    string                    `json:"slug"`
	StationGroups           string                    `json:"stationGroups"`
	TagGroups               []*TagGroupDto            `json:"tagGroups"`
	TimeSelectionRequired   bool                      `json:"timeSelectionRequired"`
	Title                   string                    `json:"title"`
	Vendor                  *VendorDto                `json:"vendor"`
	Videos                  []*VideoDto               `json:"videos"`
	CancellationPolicy      *CancellationPolicyDto    `json:"cancellationPolicy"`
	BarcodeType             string                    `json:"barcodeType"` //['QR_CODE', 'CODE_128', 'PDF_417', 'DATA_MATRIX', 'AZTEC'],
	TimeZone                string                    `json:"timeZone"`
	StoredExternally        bool                      `json:"storedExternally"`
}

type ProductInvoiceLineItemDto struct {
	CalculatedDiscount     float32 `json:"calculatedDiscount"`
	Currency               string  `json:"currency"`
	CustomDiscount         float32 `json:"customDiscount"`
	Discount               float32 `json:"discount"`
	Id                     int     `json:"id"`
	ItemBookingId          string  `json:"itemBookingId"`
	Quantity               int     `json:"quantity"`
	Tax                    *TaxDto `json:"tax"`
	TaxAmount              float32 `json:"taxAmount"`
	TaxAsMoney             *Money  `json:"taxAsMoney"`
	TaxAsText              string  `json:"taxAsText"`
	Title                  string  `json:"title"`
	Total                  float32 `json:"total"`
	TotalAsMoney           *Money  `json:"totalAsMoney"`
	TotalAsText            string  `json:"totalAsText"`
	TotalDiscounted        float32 `json:"totalDiscounted"`
	TotalDiscountedAsMoney *Money  `json:"totalDiscountedAsMoney"`
	TotalDiscountedAsText  string  `json:"totalDiscountedAsText"`
	TotalDue               float32 `json:"totalDue"`
	TotalDueAsMoney        *Money  `json:"totalDueAsMoney"`
	TotalDueAsText         string  `json:"totalDueAsText"`
	UnitPrice              float32 `json:"unitPrice"`
	UnitPriceAsMoney       *Money  `json:"unitPriceAsMoney"`
	UnitPriceAsText        string  `json:"unitPriceAsText"`
	UnitPriceDate          uint64  `json:"unitPriceDate"`
}

type RoomTypeDto struct {
	AccommodationId          int                 `json:"accommodationId"`
	AccommodationTitle       string              `json:"accommodationTitle"`
	BunkBedCount             int                 `json:"bunkBedCount"`
	Capacity                 int                 `json:"capacity"`
	Categories               []*CategoryDto      `json:"categories"`
	Code                     string              `json:"code"`
	DefaultRateId            int                 `json:"defaultRateId"`
	Description              string              `json:"description"`
	DoubleBedCount           int                 `json:"doubleBedCount"`
	Excerpt                  string              `json:"excerpt"`
	ExternalId               string              `json:"externalId"`
	ExtraLargeDoubleBedCount int                 `json:"extraLargeDoubleBedCount"`
	Extras                   []*BookableExtraDto `json:"extras"`
	Flags                    []string            `json:"flags"`
	FutonMatCount            int                 `json:"futonMatCount"`
	Id                       int                 `json:"id"`
	InternalUseOnly          bool                `json:"internalUseOnly"`
	KeyPhoto                 *PhotoDto           `json:"keyPhoto"`
	LargeDoubleBedCount      int                 `json:"largeDoubleBedCount"`
	Photos                   []*PhotoDto         `json:"photos"`
	RoomCount                int                 `json:"roomCount"`
	RoomRates                []*RoomRateDto      `json:"roomRates"`
	Shared                   bool                `json:"shared"`
	SingleBedCount           int                 `json:"singleBedCount"`
	SofaBedCount             int                 `json:"sofaBedCount"`
	Tags                     []*TagGroupDto      `json:"tags"`
	Title                    string              `json:"title"`
	VendorId                 int                 `json:"vendorId"`
}

type RoomRateDto struct {
	Id                          int                    `json:"id"`
	MaxNightsStay               int                    `json:"maxNightsStay"`
	MaxOccupants                int                    `json:"maxOccupants"`
	MinNightsStay               int                    `json:"minNightsStay"`
	StayRestrictions            bool                   `json:"stayRestrictions"`
	StayRestrictionsAllMonths   bool                   `json:"stayRestrictionsAllMonths"`
	StayRestrictionsAllWeekdays bool                   `json:"stayRestrictionsAllWeekdays"`
	StayRestrictionsMonths      []int                  `json:"stayRestrictionsMonths"`
	StayRestrictionsWeekdays    []int                  `json:"stayRestrictionsWeekdays"`
	Title                       string                 `json:"title"`
	CancellationPolicy          *CancellationPolicyDto `json:"cancellationPolicy"`
}

type LightweightRoomTypeDto struct {
	Capacity    int                 `json:"capacity"`
	Code        string              `json:"code"`
	DefaultRate *RoomRateDto        `json:"defaultRate"`
	ExternalId  string              `json:"externalId"`
	Extras      []*BookableExtraDto `json:"extras"`
	Flags       []string            `json:"flags"`
	Id          int                 `json:"id"`
	RoomRates   []*RoomRateDto      `json:"roomRates"`
	Title       string              `json:"title"`
}

type CarTypeDto struct {
	AcrissCategory           string                  `json:"acrissCategory"`
	AcrissCode               string                  `json:"acrissCode"`
	AcrissType               string                  `json:"acrissType"`
	AirConditioning          bool                    `json:"airConditioning"`
	AvgRentalPricePerDay     float32                 `json:"avgRentalPricePerDaay"`
	BaseLanguage             string                  `json:"baseLanguage"`
	BookingCutoff            int                     `json:"bookingCutoff"`
	CarRental                *ItemDto                `json:"carRental"`
	Categories               []*CategoryDto          `json:"categories"`
	Co2Emission              float32                 `json:"co2Emission"`
	PaymentCurrencies        []string                `json:"paymentCurrencies"`
	DefaultDropoffHour       int                     `json:"defaultDropoffHour"`
	DefaultDropoffLocationId int                     `json:"defaultDropoffLocattionId"`
	DefaultDropoffMinute     int                     `json:"defaultDropoffMinutte"`
	DefaultPickupHour        int                     `json:"defaultPickupHour"`
	DefaultPickupLocationId  int                     `json:"defaultPickupLocationId"`
	DefaultPickupMinute      int                     `json:"defaultPickupMinute"`
	DeliveryFee              float32                 `json:"deliveryFee"`
	Description              string                  `json:"description"`
	DoorCount                int                     `json:"doorCount"`
	DriveType                string                  `json:"driveType"`
	DropoffLocations         []*CarRentalLocationDto `json:"dropoffLocations"`
	ExampleCarModel          string                  `json:"exampleCarModel"`
	Excerpt                  string                  `json:"excerpt"`
	ExternalId               string                  `json:"externalId"`
	Extras                   []*BookableExtraDto     `json:"extras"`
	Flags                    []string                `json:"flags"`
	FuelEconomy              float32                 `json:"fuelEconomy"`
	FuelType                 string                  `json:"fuelType"`
	Id                       int                     `json:"id"`
	IncludedExtrasPrice      float32                 `json:"includedExtrasPrice"`
	KeyPhoto                 *PhotoDto               `json:"keyPhoto"`
	Keywords                 []string                `json:"keywords"`
	Languages                []string                `json:"languages"`
	LuggageCapacity          int                     `json:"luggageCapacity"`
	MaxBookableCount         int                     `json:"maxBookableCount"`
	MaxRentalHours           int                     `json:"maxRentalHours"`
	MinDriverAge             int                     `json:"minDriverAge"`
	MinRentalHours           int                     `json:"minRentalHours"`
	PassengerCapacity        int                     `json:"passengerCapacity"`
	Photos                   []*PhotoDto             `json:"photos"`
	PickupLocations          []*CarRentalLocationDto `json:"pickupLocations"`
	ProductGroupId           int                     `json:"productGroupId"`
	RentalPrice              float32                 `json:"rentalPrice"`
	RentalRestrictions       bool                    `json:"rentalRestrictions"`
	Summary                  string                  `json:"summary"`
	TagGroups                []*TagGroupDto          `json:"tagGroups"`
	Title                    string                  `json:"title"`
	TotalPrice               float32                 `json:"totalPrice"`
	TransmissionType         string                  `json:"transmissionType"`
	Vendor                   *ItemDto                `json:"vendor"`
}

type RouteScheduleDto struct {
	ArrivalHour      int      `json:"arrivalHour"`
	ArrivalMinute    int      `json:"arrivalMinute"`
	ArrivalTimeStr   string   `json:"arrivalTimeStr"`
	DepartureHour    int      `json:"departureHour"`
	DepartureMinute  int      `json:"departureMinute"`
	DepartureTimeStr string   `json:"departureTimeStr"`
	Flags            []string `json:"flags"`
	Id               int      `json:"id"`
	Peak             bool     `json:"peak"`
}
type RouteLegDto struct {
	Distance         int                 `json:"distance"`
	DistanceUnit     string              `json:"distanceUnit"` //['METERS', 'KILOMETERS'],
	ExternalId       string              `json:"externalId"`
	Flags            []string            `json:"flags"`
	FlexibleSchedule bool                `json:"flexibleSchedule"`
	From             *RouteStationDto    `json:"from"`
	Id               int                 `json:"id"`
	Schedules        []*RouteScheduleDto `json:"schedules"`
	To               *RouteStationDto    `json:"to"`
}

type availabilityExpression struct {
	Capacities               []*availabilityItemCapacity `json:"capacities"`
	Comment                  string                      `json:"comment"`
	Cron                     string                      `json:"cron"`
	CronConditionActive      bool                        `json:"cronConditionActive"`
	DateRangeConditionActive bool                        `json:"dateRangeConditionActive"`
	EndDate                  string                      `json:"endDate"`
	Flags                    []string                    `json:"flags"`
	FlagConditionActive      bool                        `json:"flagConditionActive"`
	Id                       int                         `json:"id"`
	RecurringDateRange       bool                        `json:"recurringDateRange"`
	RecurringEndDay          int                         `json:"recurringEndDay"`
	RecurringEndMonth        int                         `json:"recurringEndMonth"`
	RecurringStartDay        int                         `json:"recurringStartDay"`
	RecurringStartMonth      int                         `json:"recurringStartMonth"`
	StartDate                string                      `json:"startDate"`
}

type availabilityClosure struct {
	ClosedItems              []*availabilityItemClosure `json:"closedItems"`
	Comment                  string                     `json:"comment"`
	Cron                     string                     `json:"cron"`
	CronConditionActive      bool                       `json:"cronConditionActive"`
	DateRangeConditionActive bool                       `json:"dateRangeConditionActive"`
	EndDate                  string                     `json:"endDate"`
	Flags                    []string                   `json:"flags"`
	FlagConditionActive      bool                       `json:"flagConditionActive"`
	Id                       int                        `json:"id"`
	RecurringDateRange       bool                       `json:"recurringDateRange"`
	RecurringEndDay          int                        `json:"recurringEndDay"`
	RecurringEndMonth        int                        `json:"recurringEndMonth"`
	RecurringStartDay        int                        `json:"recurringStartDay"`
	RecurringStartMonth      int                        `json:"recurringStartMonth"`
	StartDate                string                     `json:"startDate"`
}

type RouteStationDto struct {
	AirportStation   bool         `json:"airportStation"`
	Flags            []string     `json:"flags"`
	Id               int          `json:"id"`
	Location         *LocationDto `json:"location"`
	PickupFlags      []string     `json:"pickupFlags"`
	PickupPlaceId    int          `json:"pickupPlaceId"`
	PickupStation    bool         `json:"pickupStation"`
	Regions          []*RegionDto `json:"regions"`
	ShortOrLongTitle string       `json:"shortOrLongTitle"`
	ShortTitle       string       `json:"shortTitle"`
	Title            string       `json:"title"`
}

type availabilityItemCapacity struct {
	AvailabilityItemId string `json:"availabilityItemId"`
	Capacity           int    `json:"capacity"`
	CapacityType       string `json:"capacityType"` //['LIMITED', 'UNLIMITED'],
	Id                 int    `json:"id"`
}

type availabilityItemClosure struct {
	Id   int    `json:"id"`
	Item string `json:"item"`
}

type RegionDto struct {
	Flags []string `json:"flags"`
	Id    int      `json:"id"`
	Title string   `json:"title"`
}

type BookingReservationRequestDto struct {
	Answers                     *OldBookingAnswersDto `json:"answers"`
	BookingFields               []*BookingFieldDto    `json:"bookingFields"`
	ChargeRequest               *ChargeRequestDto     `json:"chargeRequest"`
	CreatePaymentsAutomatically bool                  `json:"createPaymentsAutomatically"`
	Deposit                     bool                  `json:"deposit"`
	DepositAmount               float32               `json:"depositAmount"`
	DepositPercentage           float32               `json:"depositPercentage"`
	DiscountAmount              float32               `json:"discountAmount"`
	DiscountPercentage          float32               `json:"discountPercentage"`
	PaymentInfo                 *CustomerPaymentDto   `json:"paymentInfo"`
}

type OldBookingAnswersDto struct {
	AccommodationsBookings []*OldAccommodationBookingAnswersDto `json:"accommodationsBookings"`
	ActivityBookings       []*OldActivityBookingAnswersDto      `json:"activityBookings"`
	Answers                []*BookingAnswerDto                  `json:"answers"`
	CarRentalBookings      []*CarRentalBookingAnswersDto        `json:"carRentalBookings"`
	RouteBookings          []*RouteBookingAnswersDto            `json:"routeBookings"`
}
type ChargeRequestDto struct {
	Card                    *CardDto `json:"card"`
	ConfirmBookingOnSuccess bool     `json:"confirmBookingOnSuccess"`
}

type CustomerPaymentDto struct {
	ActiveCustomerInvoiceId int     `json:"activeCustomerInvoiceId"`
	Amount                  float32 `json:"amount"`
	AmountAsMoney           *Money  `json:"amountAsMoney"`
	AmountAsText            string  `json:"amountAsText"`
	AuthorizationCode       string  `json:"authorizationCode"`
	CardNumber              string  `json:"cardNumber"`
	Comment                 string  `json:"comment"`
	Currency                string  `json:"currency"`
	Id                      int     `json:"id"`
	PaymentContractId       int     `json:"paymentContractId"`
	PaymentId               int     `json:"paymentId"`
	PaymentProviderType     string  `json:"paymentProviderType"`
	PaymentReferenceId      string  `json:"paymentReferenceId"`
	PaymentType             string  `json:"paymentType"`
	TransactionDate         int64   `json:"transactionDate"`
}

type OldAccommodationBookingAnswersDto struct {
	AnswerGroups []*BookingAnswerGroupDto `json:"answerGroups"`
	BookingId    int                      `json:"bookingId"`
	RoomBookings []*RoomBookingAnswersDto `json:"roomBookings"`
}

type OldActivityBookingAnswersDto struct {
	AnswerGroups            []*BookingAnswerGroupDto                    `json:"answerGroups"`
	BookingId               int                                         `json:"bookingId"`
	DropoffPlaceDescription string                                      `json:"dropoffPlaceDescription"`
	DropoffPlaceId          int                                         `json:"dropoffPlaceId"`
	ExtraBookings           []*ExtraBookingAnswersDto                   `json:"extraBookings"`
	PickupPlaceDescription  string                                      `json:"pickupPlaceDescription"`
	PickupPlaceId           int                                         `json:"pickupPlaceId"`
	PickupPlaceRoomNumber   string                                      `json:"pickupPlaceRoomNumber"`
	PricingCategoryBookings []*ActivityPricingCategoryBookingAnswersDto `json:"pricingCategoryBookings"`
}

type BookingAnswerDto struct {
	Answer   string `json:"answer"`
	Group    string `json:"group"`
	Id       int    `json:"id"`
	Question string `json:"question"`
	Type     string `json:"type"`
}

type CarRentalBookingAnswersDto struct {
	AnswerGroups []*BookingAnswerGroupDto `json:"answerGroups"`
	BookingId    int                      `json:"bookingId"`
	CarBookings  []*CarBookingAnswersDto  `json:"carBookings"`
}

type RouteBookingAnswersDto struct {
	AnswerGroups []*BookingAnswerGroupDto `json:"answerGroups"`
	BookingId    int                      `json:"bookingId"`
}

type CardDto struct {
	AddressCity     string `json:"addressCity"`
	AddressCountry  string `json:"addressCountry"`
	AddressLine1    string `json:"addressLine1"`
	AddressLine2    string `json:"addressLine2"`
	AddressPostCode string `json:"addressPostCode"`
	CardNumber      string `json:"cardNumber"`
	Cvc             string `json:"cvc"`
	ExpMonth        string `json:"expMonth"`
	ExpYear         string `json:"expYear"`
	Name            string `json:"name"`
}
type Money struct {
	Amount          float32       `json:"amount"`
	AmountMajor     float32       `json:"amountMajor"`
	AmountMajorInt  int           `json:"amountMajorInt"`
	AmountMajorLong int           `json:"amountMajorLong"`
	AmountMinor     float32       `json:"amountMinor"`
	AmountMinorInt  int           `json:"amountMinorInt"`
	AmountMinorLong int           `json:"amountMinorLong"`
	CurrencyUnit    *CurrencyUnit `json:"currencyUnit"`
	MinorPart       int           `json:"minorPart"`
	Negative        bool          `json:"negative"`
	NegativeOrZero  bool          `json:"negativeOrZero"`
	Positive        bool          `json:"positive"`
	PositiveOrZero  bool          `json:"positiveOrZero"`
	Scale           int           `json:"scale"`
	Zero            bool          `json:"zero"`
}
type BookingAnswerGroupDto struct {
	Answers             []*BookingAnswerDto      `json:"answers"`
	Group               string                   `json:"group"`
	Name                string                   `json:"name"`
	QandA               []*QuestionAnswerPairDto `json:"qandA"`
	QuestionsAndAnswers []*QuestionAnswerPairDto `json:"questionsAndAnswers"`
}

type RoomBookingAnswersDto struct {
	AnswerGroups  []*BookingAnswerGroupDto  `json:"answerGroups"`
	BookingId     int                       `json:"bookingId"`
	ExtraBookings []*ExtraBookingAnswersDto `json:"extraBookings"`
	RoomId        int                       `json:"roomId"`
}

type ExtraBookingAnswersDto struct {
	AnswerGroups []*BookingAnswerWithIdGroupDto `json:"answerGroups"`
	BookingId    int                            `json:"bookingId"`
	ExtraId      int                            `json:"extraId"`
}

type ActivityPricingCategoryBookingAnswersDto struct {
	AnswerGroups []*BookingAnswerGroupDto `json:"answerGroups"`
	BookingId    int                      `json:"bookingId"`
}

type CarBookingAnswersDto struct {
	AnswerGroups  []*BookingAnswerGroupDto  `json:"answerGroups"`
	BookingId     int                       `json:"bookingId"`
	ExtraBookings []*ExtraBookingAnswersDto `json:"extraBookings"`
}

type CurrencyUnit struct {
	Code                  string   `json:"code"`
	CountryCodes          []string `json:"countryCodes"`
	CurrencyCode          string   `json:"currencyCode"`
	DecimalPlaces         int      `json:"decimalPlaces"`
	DefaultFractionDigits int      `json:"defaultFractionDigits"`
	Numeric3Code          string   `json:"numeric3Code"`
	NumericCode           int      `json:"numericCode"`
	PseudoCurrency        bool     `json:"pseudoCurrency"`
	Symbol                string   `json:"symbol"`
}

type QuestionAnswerPairDto struct {
	Answer           *BookingAnswerWithIdDto `json:"answer"`
	AnswerAsString   string                  `json:"answerAsString"`
	Question         *QuestionDto            `json:"question"`
	QuestionAsString string                  `json:"questionAsString"`
}

type BookingAnswerWithIdGroupDto struct {
	Answers []*BookingAnswerWithIdDto `json:"answers"`
	Name    string                    `json:"name"`
}

type BookingAnswerWithIdDto struct {
	Answer     string   `json:"answer"`
	Flags      []string `json:"flags"`
	Group      string   `json:"group"`
	Id         int      `json:"id"`
	Question   string   `json:"question"`
	QuestionId int      `json:"questionId"`
	Type       string   `json:"type"`
}

type ActivityPriceListDto struct {
	ActivityId        int                           `json:"activityId"`
	IsPriceConverted  bool                          `json:"isPriceConverted"`
	ConversionRate    float32                       `json:"conversionRate"`
	DefaultCurrency   string                        `json:"defaultCurrency"`
	PricesByDateRange []*ActivityPriceListDateRange `json:"pricesByDateRange"`
}

type ActivityPriceListDateRange struct {
	From  string                   `json:"from"`
	To    string                   `json:"to"`
	Rates []*ActivityRatePricesDto `json:"rates"`
}

type ActivityRatePricesDto struct {
	RateId       int                 `json:"rateId"`
	Title        string              `json:"title"`
	Price        *PriceDto           `json:"price"`
	Passengers   []*CategoryPriceDto `json:"passengers"`
	PickupPrice  *PriceDto           `json:"pickupPrice"`
	DropoffPrice *PriceDto           `json:"dropoffPrice"`
	Extras       []*ExtraPriceDto    `json:"extras"`
}

type PriceDto struct {
	Currency      string  `json:"currency"`
	Amount        float32 `json:"amount"`
	OriginAmount  float32 `json:"originAmount"`
	Commission    float32 `json:"commission"`
	LoyaltyPoints float32 `json:"loyaltyPoints"`
	OfWhichTax    float32 `json:"ofWhichTax"`
	PriceNotFound bool    `json:"priceNotFound"`
}

type CategoryPriceDto struct {
	PricingCategoryId int               `json:"pricingCategoryId"`
	Title             string            `json:"title"`
	TicketCategory    string            `json:"ticketCategory"`
	Price             *PriceDto         `json:"price"`
	PickupPrice       *PriceDto         `json:"pickupPrice"`
	DropoffPrice      *PriceDto         `json:"dropoffPrice"`
	Extras            []*ExtraPriceDto  `json:"extras"`
	TieredPrices      []*TieredPriceDto `json:"tieredPrices"`
}

type ExtraPriceDto struct {
	ExtraId int       `json:"extraId"`
	Title   string    `json:"title"`
	Price   *PriceDto `json:"price"`
}

type TieredPriceDto struct {
	MinPassengersRequired int     `json:"minPassengersRequired"`
	MaxPassengersRequired int     `json:"maxPassengersRequired"`
	Currency              string  `json:"currency"`
	Amount                float32 `json:"amount"`
	OfWhichTax            float32 `json:"ofWhichTax"`
	PriceNotFound         bool    `json:"priceNotFound"`
}

type Availability struct {
	Id                       string                   `json:"id"`
	ActivityId               int                      `json:"activityId"`
	ActivityTitle            string                   `json:"activityTitle"`
	ActivityOwnerId          int                      `json:"activityOwnerId"`
	ActivityOwnerTitle       string                   `json:"activityOwnerTitle"`
	StartTime                string                   `json:"startTime"`
	StartTimeId              int                      `json:"startTimeId"`
	StartTimeLabel           string                   `json:"startTimeLabel"`
	Flexible                 bool                     `json:"flexible"`
	Date                     int                      `json:"date"`
	LocalizedDate            string                   `json:"localizedDate"`
	AvailabilityCount        int                      `json:"availabilityCount"`
	BookedParticipants       int                      `json:"bookedParticipants"`
	MinParticipants          int                      `json:"minParticipants"`
	MinParticipantsToBookNow int                      `json:"minParticipantsToBookNow"`
	ProductGroupId           int                      `json:"productGroupId"`
	RecurrenceId             int                      `json:"recurrenceId"`
	PickupAllotment          bool                     `json:"pickupAllotment"`
	PickupAvailabilityCount  int                      `json:"pickupAvailabilityCount"`
	UnlimitedAvailability    bool                     `json:"unlimitedAvailability"`
	Rates                    []*ActivityRateDto       `json:"rates"`
	PricesByRate             []*ActivityRatePrices    `json:"pricesByRate"`
	ComboActivity            bool                     `json:"comboActivity"`
	Flags                    []string                 `json:"flags"`
	ComboStartTimes          []*ComboStartTimeInfoDto `json:"comboStartTimes"`
	DefaultPrice             float32                  `json:"defaultPrice"`
	PricesByCategory         map[string]float32       `json:"pricesByCategory"`
	PickupPrice              float32                  `json:"pickupPrice"`
	PickupPricesByCategory   map[string]float32       `json:"pickupPricesByCategory"`
	DropoffPrice             float32                  `json:"dropoffPrice"`
	DropoffPricesByCategory  map[string]float32       `json:"dropoffPricesByCategory"`
	ExtraPrices              map[string]float32       `json:"extraPrices"`
	GuidedLanguages          []string                 `json:"guidedLanguages"`
	Unavailable              bool                     `json:"unavailable"`
	PickupSoldOut            bool                     `json:"pickupSoldOut"`
	SoldOut                  bool                     `json:"soldOut"`
	CancellationPolicyText   string                   `json:"cancellationPolicyText"`
}

type CancellationPolicyDto struct {
	Id            int               `json:"id"`
	Title         string            `json:"title"`
	PenaltyRules  []*PenaltyRuleDto `json:"penaltyRules"`
	Tax           *TaxDto           `json:"tax"`
	DefaultPolicy bool              `json:"defaultPolicy"`
}

type CustomerFieldReferenceDto struct {
	Field    string `json:"field"`
	Required bool   `json:"required"`
}

type TagGroupDto struct {
	Exclusive           bool      `json:"exclusive"`
	ExternalId          string    `json:"externalId"`
	FacetName           string    `json:"facetName"`
	Flags               []string  `json:"flags"`
	Group               bool      `json:"group"`
	Id                  int       `json:"id"`
	OwnerId             int       `json:"ownerId"`
	ProductCategory     string    `json:"productCategory"`
	SharedWithSuppliers bool      `json:"sharedWithSuppliers"`
	SubCategory         string    `json:"subCategory"`
	Tags                []*TagDto `json:"tags"`
	Title               string    `json:"title"`
}
type CategoryDto struct {
	AllowsSelectingMultipleChildren bool           `json:"allowsSelectingMultipleChildren"`
	Categories                      []*CategoryDto `json:"categories"`
	Flags                           []string       `json:"flags"`
	Id                              int            `json:"id"`
	Title                           string         `json:"title"`
}

type VendorDto struct {
	Id                       int    `json:"id"`
	Title                    string `json:"title"`
	CurrencyCode             string `json:"currencyCode"`
	ShowInvoiceIdOnTicket    bool   `json:"showInvoiceIdOnTicket"`
	ShowAgentDetailsOnTicket bool   `json:"showAgentDetailsOnTicket"`
	ShowPaymentsOnInvoice    bool   `json:"showPaymentsOnInvoice"`
	CompanyEmailIsDefault    bool   `json:"companyEmailIsDefault"`
}

type AccessibilityType struct {
	// string //['LIMITED_MOBILITY', 'LIMITED_SIGHT', 'WHEELCHAIR', 'STROLLER_OR_PRAM']
}

type Place struct {
	Id                       int      `json:"id"`
	Created                  []int    `json:"created"`
	Type                     string   `json:"type"`
	Title                    string   `json:"title"`
	Code                     string   `json:"code"`
	Address                  *Address `json:"address"`
	PickupTicketDescription  string   `json:"pickupTicketDescription"`
	DropoffTicketDescription string   `json:"dropoffTicketDescription"`
	Labels                   []string `json:"labels"`
}

type ActivityBookingQuestion struct {
	Id                              int             `json:"id"`
	PersonalData                    bool            `json:"personalData"`
	QuestionCode                    string          `json:"questionCode"`
	Label                           string          `json:"label"`
	Help                            string          `json:"help"`
	Placeholder                     string          `json:"placeholder"`
	Required                        bool            `json:"required"`
	DefaultValue                    string          `json:"defaultValue"`
	DataType                        string          `json:"dataType"`
	Flags                           []string        `json:"flags"`
	SelectFromOptions               bool            `json:"selectFromOptions"`
	SelectMultiple                  bool            `json:"selectMultiple"`
	Options                         []*AnswerOption `json:"options"`
	Context                         string          `json:"context"`
	PricingCategoryTriggerSelection string          `json:"pricingCategoryTriggerSelection"`
	PricingCategoryTriggers         []interface{}   `json:"pricingCategoryTriggers"`
	RateTriggerSelection            string          `json:"rateTriggerSelection"`
	RateTriggers                    []interface{}   `json:"rateTriggers"`
	ExtraTriggerSelection           string          `json:"extraTriggerSelection"`
	ExtraTriggers                   []interface{}   `json:"extraTriggers"`
}

type GeoPlace struct {
	Country           string    `json:"country"`
	CountryCode       string    `json:"countryCode"`
	City              string    `json:"city"`
	CityCode          string    `json:"cityCode"`
	GeoLocationCenter *GeoPoint `json:"geoLocationCenter"`
}

type ComboPart struct {
	Id int `json:"id"`
}

type ActivityCategory struct {
	// string //['WALKING_TOUR', 'BUS_OR_MINIVAN_TOUR', 'AIR_OR_HELICOPTER_TOUR', 'SAILING_OR_BOAT_TOUR', 'PRIVATE_CAR_TOUR', 'SEGWAY_TOUR', 'SNOWMOBILE_TOUR', 'ATV_OR_QUAD_TOUR', 'BIKE_TOUR', 'HOP_ON_HOP_OFF_TOUR', 'TOURIST_PASS', 'RAIL_PASS', 'AMUSEMENT_PARK', 'AIRPORT_LOUNGE', 'SHOWS_AND_MUSICALS', 'SPECTATOR_SPORTS', 'FESTIVAL', 'MUSEUMS_AND_EXHIBITIONS', 'SIGHTSEEING_ATTRACTION', 'ZOOS_AND_AQUARIUMS', 'SIGHTSEEING', 'ARTS_AND_CULTURE', 'CLASSES_AND_WORKSHOPS', 'CULINARY', 'NIGHTLIFE', 'SHOPPING', 'PHOTOGRAPHY', 'TV_AND_MOVIES', 'ESCAPE_GAME', 'SPA_AND_WELLNESS', 'ADVENTURE', 'WATER', 'NATURE', 'SAFARI_AND_WILDLIFE', 'BIRDWATCHING', 'DOLPHIN_OR_WHALEWATCHING', 'SURFING', 'CANOEING', 'CAVING', 'CLIMBING', 'DIVING', 'GLACIER_HIKING', 'HIKING', 'HORSEBACK_RIDING', 'ICE_CLIMBING', 'KAYAKING', 'RAFTING', 'SEA_ANGLING', 'HUNTING', 'FISHING', 'SKIING', 'SNORKELING']
}

type ActivityAttribute struct {
	// string //['FAMILY_FRIENDLY', 'ECO_FRIENDLY', 'ROMANTIC', 'LUXURY', 'RAINY_DAY', 'SKIP_THE_LINE', 'GROUP_FRIENDLY', 'INDOOR', 'OUTDOOR', 'PRIVATE_ACTIVITY', 'TAILOR_MADE', 'BEACH', 'ADULTS_ONLY', 'COUPLES', 'SENIOR', 'YOUTH', 'VOLUNTEERS']
}

type Guidance struct {
	Id           int      `json:"id"`
	Created      []int    `json:"created"`
	GuidanceType string   `json:"guidanceType"`
	Languages    []string `json:"languages"`
}

type ActivityRateDto struct {
	Id                     int                        `json:"id"`
	Title                  string                     `json:"title"`
	Description            string                     `json:"description"`
	Index                  int                        `json:"index"`
	RateCode               string                     `json:"rateCode"`
	PricedPerPerson        bool                       `json:"pricedPerPerson"`
	MinPerBooking          int                        `json:"minPerBooking"`
	MaxPerBooking          int                        `json:"maxPerBooking"`
	CancellationPolicy     *CancellationPolicyDto     `json:"cancellationPolicy"`
	PickupSelectionType    string                     `json:"pickupSelectionType"`
	PickupPricingType      string                     `json:"pickupPricingType"`
	PickupPricedPerPerson  bool                       `json:"pickupPricedPerPerson"`
	DropoffSelectionType   string                     `json:"dropoffSelectionType"`
	DropoffPricingType     string                     `json:"dropoffPricingType"`
	DropoffPricedPerPerson bool                       `json:"dropoffPricedPerPerson"`
	ExtraConfigs           []*ActivityRateExtraConfig `json:"extraConfigs"`
	StartTimeIds           []int                      `json:"startTimeIds"`
	TieredPricingEnabled   bool                       `json:"tieredPricingEnabled"`
	Tiers                  []*inline_model_18         `json:"tiers"`
	PricingCategoryIds     []int                      `json:"pricingCategoryIds"`
	Details                []string                   `json:"details"`
}

type PricingCategoryDto struct {
	Id                     int      `json:"id"`
	Title                  string   `json:"title"`
	TicketCategory         string   `json:"ticketCategory"`
	Occupancy              int      `json:"occupancy"`
	GroupSize              int      `json:"groupSize"`
	AgeQualified           bool     `json:"ageQualified"`
	MinAge                 int      `json:"minAge"`
	MaxAge                 int      `json:"maxAge"`
	Dependent              bool     `json:"dependent"`
	MasterCategoryId       int      `json:"masterCategoryId"`
	MaxPerMaster           int      `json:"maxPerMaster"`
	SumDependentCategories bool     `json:"sumDependentCategories"`
	MaxDependentSum        int      `json:"maxDependentSum"`
	InternalUseOnly        bool     `json:"internalUseOnly"`
	Flags                  []string `json:"flags"`
	DefaultCategory        bool     `json:"defaultCategory"`
	FullTitle              string   `json:"fullTitle"`
}

type AgendaItemDto struct {
	Id       int          `json:"id"`
	Index    int          `json:"index"`
	Title    string       `json:"title"`
	Excerpt  string       `json:"excerpt"`
	Body     string       `json:"body"`
	Day      int          `json:"day"`
	Flags    []string     `json:"flags"`
	Location *LocationDto `json:"location"`
	KeyPhoto *PhotoDto    `json:"keyPhoto"`
	Photos   []*PhotoDto  `json:"photos"`
}

type StartTimeDto struct {
	Id                     int      `json:"id"`
	Label                  string   `json:"label"`
	Hour                   int      `json:"hour"`
	Minute                 int      `json:"minute"`
	OverrideTimeWhenPickup bool     `json:"overrideTimeWhenPickup"`
	PickupHour             int      `json:"pickupHour"`
	PickupMinute           int      `json:"pickupMinute"`
	DurationType           string   `json:"durationType"`
	VoucherPickupMsg       string   `json:"voucherPickupMsg"`
	ExternalId             string   `json:"externalId"`
	Duration               int      `json:"duration"`
	DurationMinutes        int      `json:"durationMinutes"`
	DurationHours          int      `json:"durationHours"`
	DurationDays           int      `json:"durationDays"`
	DurationWeeks          int      `json:"durationWeeks"`
	Flags                  []string `json:"flags"`
}

type BookableExtraDto struct {
	Id                int            `json:"id"`
	ExternalId        string         `json:"externalId"`
	Title             string         `json:"title"`
	Information       string         `json:"information"`
	Included          bool           `json:"included"`
	Free              bool           `json:"free"`
	ProductGroupId    int            `json:"productGroupId"`
	PricingType       string         `json:"pricingType"`
	PricingTypeLabel  string         `json:"pricingTypeLabel"`
	Price             float32        `json:"price"`
	IncreasesCapacity bool           `json:"increasesCapacity"`
	MaxPerBooking     int            `json:"maxPerBooking"`
	LimitByPax        bool           `json:"limitByPax"`
	Flags             []string       `json:"flags"`
	Questions         []*QuestionDto `json:"questions"`
}

type ActivityRouteDto struct {
	Center       *GeoPoint   `json:"center"`
	End          *GeoPoint   `json:"end"`
	MapZoomLevel int         `json:"mapZoomLevel"`
	SameStartEnd bool        `json:"sameStartEnd"`
	Start        *GeoPoint   `json:"start"`
	Waypoints    []*GeoPoint `json:"waypoints"`
}

type OpeningHours struct {
	Id        int                  `json:"id"`
	Created   []int                `json:"created"`
	Monday    *OpeningHoursWeekday `json:"monday"`
	Tuesday   *OpeningHoursWeekday `json:"tuesday"`
	Wednesday *OpeningHoursWeekday `json:"wednesday"`
	Thursday  *OpeningHoursWeekday `json:"thursday"`
	Friday    *OpeningHoursWeekday `json:"friday"`
	Saturday  *OpeningHoursWeekday `json:"saturday"`
	Sunday    *OpeningHoursWeekday `json:"sunday"`
}

type SeasonalOpeningHours struct {
	Id         int                  `json:"id"`
	Created    []int                `json:"created"`
	Monday     *OpeningHoursWeekday `json:"monday"`
	Tuesday    *OpeningHoursWeekday `json:"tuesday"`
	Wednesday  *OpeningHoursWeekday `json:"wednesday"`
	Thursday   *OpeningHoursWeekday `json:"thursday"`
	Friday     *OpeningHoursWeekday `json:"friday"`
	Saturday   *OpeningHoursWeekday `json:"saturday"`
	Sunday     *OpeningHoursWeekday `json:"sunday"`
	StartYear  int                  `json:"startYear"`
	EndYear    int                  `json:"endYear"`
	StartMonth int                  `json:"startMonth"`
	StartDay   int                  `json:"startDay"`
	EndMonth   int                  `json:"endMonth"`
	EndDay     int                  `json:"endDay"`
}

type DisplaySettings struct {
	ShowPickupPlaces           bool              `json:"showPickupPlaces"`
	ShowRouteMap               bool              `json:"showRouteMap"`
	SelectRateBasedOnStartTime bool              `json:"selectRateBasedOnStartTime"`
	CustomFields               []*CustomFieldDto `json:"customFields"`
}

type PenaltyRuleDto struct {
	Id          int     `json:"id"`
	CutoffHours int     `json:"cutoffHours"`
	Charge      float32 `json:"charge"`
	ChargeType  string  `json:"chargeType"`
}

type TaxDto struct {
	Id         int     `json:"id"`
	Included   bool    `json:"included"`
	Percentage float32 `json:"percentage"`
	Title      string  `json:"title"`
}

type TagDto struct {
	Exclusive   bool     `json:"exclusive"`
	FacetName   string   `json:"facetName"`
	Flags       []string `json:"flags"`
	GroupId     int      `json:"groupId"`
	Id          int      `json:"id"`
	OwnerId     int      `json:"ownerId"`
	ParentTagId int      `json:"parentTagId"`
	Title       string   `json:"title"`
}

type Address struct {
	Id           int          `json:"id"`
	AddressLine1 string       `json:"addressLine1"`
	AddressLine2 string       `json:"addressLine2"`
	AddressLine3 string       `json:"addressLine3"`
	City         string       `json:"city"`
	State        string       `json:"state"`
	PostalCode   string       `json:"postalCode"`
	CountryCode  string       `json:"countryCode"`
	MapZoomLevel int          `json:"mapZoomLevel"`
	GeoPoint     *BomGeoPoint `json:"geoPoint"`
	UnLocode     *UnLocode    `json:"unLocode"`
}

type AnswerOption struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type CancellationPolicy struct {
	Id           int            `json:"id"`
	Created      []int          `json:"created"`
	Title        string         `json:"title"`
	Tax          *Tax           `json:"tax"`
	PenaltyRules []*PenaltyRule `json:"penaltyRules"`
}

type ActivityRateExtraConfig struct {
	Id              int    `json:"id"`
	ActivityExtraId int    `json:"activityExtraId"`
	SelectionType   string `json:"selectionType"`
	PricingType     string `json:"pricingType"`
	PricedPerPerson bool   `json:"pricedPerPerson"`
}

type inline_model_18 struct {
	MinPassengersRequired int `json:"minPassengersRequired"`
	MaxPassengersRequired int `json:"maxPassengersRequired"`
	PricingCategoryId     int `json:"pricingCategoryId"`
	ActivityRateId        int `json:"activityRateId"`
}

type QuestionDto struct {
	Active         bool     `json:"active"`
	AnswerRequired bool     `json:"answerRequired"`
	Flags          []string `json:"flags"`
	Id             int      `json:"id"`
	Label          string   `json:"label"`
	Options        string   `json:"options"`
	Type           string   `json:"type"`
}

type OpeningHoursWeekday struct {
	Id            int                         `json:"id"`
	Created       []int                       `json:"created"`
	Open24Hours   bool                        `json:"open24Hours"`
	TimeIntervals []*OpeningHoursTimeInterval `json:"timeIntervals"`
}

type BomGeoPoint struct {
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
}

type UnLocode struct {
	City    string `json:"city"`
	Country string `json:"country"`
}

type Tax struct {
	Id           int           `json:"id"`
	Created      []int         `json:"created"`
	Title        string        `json:"title"`
	Included     bool          `json:"included"`
	RoundingMode string        `json:"roundingMode"`
	Currency     string        `json:"currency"`
	Percentages  []*Percentage `json:"percentages"`
}

type PenaltyRule struct {
	Id          int     `json:"id"`
	Created     []int   `json:"created"`
	CutoffHours int     `json:"cutoffHours"`
	Percentage  float32 `json:"percentage"`
}

type OpeningHoursTimeInterval struct {
	OpenFrom       []int     `json:"openFrom"`
	OpenForHours   int       `json:"openForHours"`
	OpenForMinutes int       `json:"openForMinutes"`
	Frequency      *Duration `json:"frequency"`
}

type Percentage struct {
	Id          int     `json:"id"`
	Created     []int   `json:"created"`
	Title       string  `json:"title"`
	Percentage  float32 `json:"percentage"`
	Compounding bool    `json:"compounding"`
}

type Duration struct {
	Minutes int `json:"minutes"`
	Hours   int `json:"hours"`
	Days    int `json:"days"`
	Weeks   int `json:"weeks"`
}

type Inline_Model1 struct {
	Id                       string                   `json:"id"`
	ActivityId               int                      `json:"activityId"`
	ActivityTitle            string                   `json:"activityTitle"`
	ActivityOwnerId          int                      `json:"activityOwnerId"`
	ActivityOwnerTitle       string                   `json:"activityOwnerTitle"`
	StartTime                string                   `json:"startTime"`
	StartTimeId              int                      `json:"startTimeId"`
	StartTimeLabel           string                   `json:"startTimeLabel"`
	Flexible                 bool                     `json:"flexible"`
	Date                     int                      `json:"date"`
	LocalizedDate            string                   `json:"localizedDate"`
	AvailabilityCount        int                      `json:"availabilityCount"`
	BookedParticipants       int                      `json:"bookedParticipants"`
	MinParticipants          int                      `json:"minParticipants"`
	MinParticipantsToBookNow int                      `json:"minParticipantsToBookNow"`
	ProductGroupId           int                      `json:"productGroupId"`
	RecurrenceId             int                      `json:"recurrenceId"`
	PickupAllotment          bool                     `json:"pickupAllotment"`
	PickupAvailabilityCount  int                      `json:"pickupAvailabilityCount"`
	UnlimitedAvailability    bool                     `json:"unlimitedAvailability"`
	DefaultRateId            int                      `json:"defaultRateId"`
	Rates                    []*ActivityRateDto       `json:"rates"`
	PricesByRate             []*ActivityRatePrices    `json:"pricesByRate"`
	ComboActivity            bool                     `json:"comboActivity"`
	ComboStartTimes          []*ComboStartTimeInfoDto `json:"comboStartTimes"`
	Flags                    []string                 `json:"flags"`
	DefaultPrice             float32                  `json:"defaultPrice"`
	PricesByCategory         map[string]float32       `json:"pricesByCategory"`
	PickupPrice              float32                  `json:"pickupPrice"`
	PickupPricesByCategory   map[string]float32       `json:"pickupPricesByCategory"`
	DropoffPrice             float32                  `json:"dropoffPrice"`
	DropoffPricesByCategory  map[string]float32       `json:"dropoffPricesByCategory"`
	ExtraPrices              map[string]float32       `json:"extraPrices"`
	GuidedLanguages          []string                 `json:"guidedLanguages"`
	Unavailable              bool                     `json:"unavailable"`
	PickupSoldOut            bool                     `json:"pickupSoldOut"`
	SoldOut                  bool                     `json:"soldOut"`
}

type ActivityRatePrices struct {
	ActivityRateId              int            `json:"activityRateId"`
	PricePerBooking             *SimpleMoney   `json:"pricePerBooking"`
	PricePerCategoryUnit        []*PriceByItem `json:"pricePerCategoryUnit"`
	PickupPrice                 *SimpleMoney   `json:"pickupPrice"`
	PickupPricePerCategoryUnit  []*PriceByItem `json:"pickupPricePerCategoryUnit"`
	DropoffPrice                *SimpleMoney   `json:"dropoffPrice"`
	DropoffPricePerCategoryUnit []*PriceByItem `json:"dropoffPricePerCategoryUnit"`
	ExtraPricePerUnit           []*PriceByItem `json:"extraPricePerUnit"`
	ExtraPricePerCategoryUnit   []*PriceByItem `json:"extraPricePerCategoryUnit"`
}

type ComboStartTimeInfoDto struct {
	Id                int `json:"id"`
	TargetActivityId  int `json:"targetActivityId"`
	TargetStartTimeId int `json:"targetStartTimeId"`
}

type SimpleMoney struct {
	Amount   float32 `json:"amount"`
	Currency string  `json:"currency"`
}

type PriceByItem struct {
	Id                      int            `json:"id"`
	Amount                  *SimpleMoney   `json:"amount"`
	MinParticipantsRequired int            `json:"minParticipantsRequired"`
	MaxParticipantsRequired int            `json:"maxParticipantsRequired"`
	Prices                  []*PriceByItem `json:"prices"`
}
