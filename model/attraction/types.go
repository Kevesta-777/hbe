package attraction

import (
	"strings"
	"time"
)

type CountryResponse struct {
	OperationId string     `json:"operationId"`
	Countries   []*Country `json:"countries"`
}

type DestinationResponse struct {
	OperationId string   `json:"operationId"`
	Country     *Country `json:"country"`
}

type CurrencyResponse struct {
	OperationId string          `json:"operationId"`
	Currencies  []*CodeNameData `json:"currencies"`
}
type LanguageResponse struct {
	OperationId string          `json:"operationId"`
	Languages   []*CodeNameData `json:"languages"`
}

type HotelResponse struct {
	OperationId string   `json:"operationId"`
	Hotels      []*Hotel `json:"hotels"`
}

type SegmentResponse struct {
	OperationId        string               `json:"operationId"`
	SegmentationGroups []*SegmentationGroup `json:"segmentationGroups"`
}

type ContentSimpleResponse struct {
	OperationId       string             `json:"operationId"`
	ActivitiesContent []*ActivityContent `json:"activitiesContent"`
}

type SearchRequest struct {
	Filters    []*SearchFilter `json:"filters"`
	From       string          `json:"from"`
	To         string          `json:"to"`
	Language   string          `json:"language"`
	Paxes      []*Pax          `json:"paxes"`
	Pagination *Pagination     `json:"pagination"`
	Order      string          `json:"order"`
}

type SearchResponse struct {
	OperationId string      `json:"operationId"`
	Pagination  *Pagination `json:"pagination"`
	AuditData   *AuditData  `json:"auditData"`
	Activities  []*Activity `json:"activities"`
}

type DetailRequest struct {
	Code         string  `json:"code"`
	ModalityCode string  `json:"modalityCode,omitempty"`
	From         string  `json:"from"`
	To           string  `json:"to"`
	Language     string  `json:"language"`
	Paxes        []*Pax  `json:"paxes"`
	Pickup       *Pickup `json:"pickup"`
}

type DetailResponse struct {
	OperationId string    `json:"operationId"`
	Activity    *Activity `json:"activity"`
}

type RetrievePickupRequest struct {
	Code         string     `json:"pickupRetrievalKey"`
	From         string     `json:"from"`
	To           string     `json:"to"`
	SessionCode  string     `json:"sessionCode"`
	LanguageCode string     `json:"languageCode"`
	HotelCode    *HotelCode `json:"hotelCode,omitempty"`
}

type RetrievePickupResponse struct {
	OperationId string            `json:"operationId"`
	Pickups     []*PickupResponse `json:"pickups"`
}

type BookingPreConfirmRequest struct {
	Language        string             `json:"language"`
	ClientReference string             `json:"clientReference"`
	Holder          *Holder            `json:"holder"`
	Activities      []*ActivityRequest `json:"activities"`
}
type BookingConfirmRequest struct {
	Language         string             `json:"language"`
	ClientReference  string             `json:"clientReference"`
	Holder           *Holder            `json:"holder"`
	Activities       []*ActivityRequest `json:"activities"`
	PreferedLanguage string             `json:"preferedLanguage"`
	ServiceLanguage  string             `json:"serviceLanguage"`
	RateKey          string             `json:"rateKey"`
	Session          string             `json:"session"`
	From             string             `json:"from"`
	To               string             `json:"to"`
	Paxes            []*Pax             `json:"paxes"`
}

type ActivityRequest struct {
	PreferedLanguage string    `json:"preferedLanguage"`
	ServiceLanguage  string    `json:"serviceLanguage"`
	RateKey          string    `json:"rateKey"`
	Session          string    `json:"session"`
	From             string    `json:"from"`
	To               string    `json:"to"`
	Paxes            []*Pax    `json:"paxes"`
	Answers          []*Answer `json:"answers"`
	Comments         []string  `json:"comments"`
}

type Answer struct {
	Question *Question `json:"question"`
	Answer   string    `json:"answer"`
}

type Question struct {
	Code     string `json:"code"`
	Text     string `json:"text"`
	Required bool   `json:"required"`
	Answer   string `json:"answer"`
}

type PickupResponse struct {
	RateKey          string         `json:"rateKey"`
	PaxAmounts       []*PaxAmount   `json:"amountsFrom"`
	OperationDate    *OperationDate `json:"operationDate"`
	PickupName       string         `json:"pickupName"`
	ShortDescription string         `json:"shortDescription"`
	Description      string         `json:"description"`
	Geolocation      *Geolocation   `json:"geolocation"`
	Time             string         `json:"time"`
	HotelCode        string         `json:"hotelCode"`
	HotelName        string         `json:"hotelName"`
	ModalityCode     string         `json:"modalityCode"`
	ValidMonday      bool           `json:"validMonday"`
	ValidTuesday     bool           `json:"validTuesday"`
	ValidWednesday   bool           `json:"validWednesday"`
	ValidThursday    bool           `json:"validThursday"`
	ValidFriday      bool           `json:"validFriday"`
	ValidSaturday    bool           `json:"validSaturday"`
	ValidSunday      bool           `json:"validSunday"`
	PickupPointCode  string         `json:"pickupPointCode"`
	Generic          bool           `json:"generic"`
}

type HotelCode struct {
	Tti   int `json:"tti,omitempty"`
	Giata int `json:"giata,omitempty"`
	Hotel int `json:"hotel,omitempty"`
}

type PreConfirmRequest struct {
	ClientReference string            `json:"clientReference"`
	Language        string            `json:"language"`
	Holder          *Holder           `json:"holder"`
	Activities      []*ActivitySimple `json:"activities"`
}

type ConfirmRequest struct {
	ClientReference string            `json:"clientReference"`
	Language        string            `json:"language"`
	Holder          *Holder           `json:"holder"`
	Activities      []*ActivitySimple `json:"activities"`
}
type BookingDetailResponse struct {
	OperationId string   `json:"operationId"`
	Booking     *Booking `json:"booking,omitempty"`
	Errors      []*Error `json:"errors"`
}

func (m *BookingDetailResponse) IsConfirmed() bool {
	return m.Booking != nil && strings.ToUpper(m.Booking.Status) == "CONFIRMED"
}

type Error struct {
	Code                string `json:"code"`
	Text                string `json:"text"`
	InternalDescription string `json:"internalDescription"`
}

type CancelRequest struct {
	ClientReference string `json:"clientReference"`
	Language        string `json:"language"`
}

type Booking struct {
	CreationDate string `json:"creationDate"`
	//CreationUser time.Time    `json:"creationUser"`
	PaymentData *PaymentData `json:"paymentData"`

	Reference string `json:"reference"`
	Status    string `json:"status"`

	Currency        string             `json:"currency"`
	PendingAmount   float32            `json:"pendingAmount"`
	ClientReference string             `json:"clientReference"`
	Holder          *Holder            `json:"holder"`
	Total           float32            `json:"total"`
	TotalNet        float32            `json:"totalNet"`
	Activities      []*BookingActivity `json:"activities"`
}

type PaxInfo struct {
	CustomerId       string            `json:"customerId"`
	Age              int               `json:"age"`
	PaxType          string            `json:"paxType"`
	BirthDate        string            `json:"birthDate"`
	Passport         string            `json:"passport"`
	Surname          string            `json:"surname"`
	Name             string            `json:"name"`
	Title            string            `json:"title"`
	Email            string            `json:"email"`
	Address          string            `json:"address"`
	ZipCode          string            `json:"zipCode"`
	Telephones       []string          `json:"telephones"`
	Mailing          bool              `json:"mailing"`
	MailUpdDate      string            `json:"mailUpdDate"`
	Country          string            `json:"country"`
	Seat             []*Seat           `json:"seat"`
	ConfirmationCode *ConfirmationCode `json:"confirmationCode"`
}

func (m *PaxInfo) IsAdult() bool {
	return strings.ToUpper(m.PaxType) == "AD"
}

type ConfirmationCode struct {
	UnitType string `json:"unitType"`
	Code     string `json:"code"`
}

type Seat struct {
	EntranceDoor string `json:"entranceDoor"`
	Gate         string `json:"gate"`
	Row          string `json:"row"`
	Seat         string `json:"seat"`
}

type BookingActivity struct {
	Id                  string               `json:"id"`
	Code                string               `json:"code"`
	Name                string               `json:"name"`
	DateFrom            string               `json:"dateFrom"`
	DateTo              string               `json:"dateTo"`
	ContactInfo         *ActivityContactInfo `json:"contactInfo"`
	AgencyCommission    *AgencyCommission    `json:"agencyCommission"`
	AmountDetail        *PaxAmount           `json:"amountDetail"`
	TotalAmount         *PaxAmount           `json:"totalAmount"`
	ProviderInformation *ProviderInformation `json:"providerInformation"`
	Pickup              *PickupData          `json:"pickup"`
	Bundles             *BundledService      `json:"bundles"`
	Status              string               `json:"status"` // CONFIRMED, CANCELLED, MODIFIED
	Supplier            *SupplierInformation `json:"supplier"`
	Comments            []*Comment2          `json:"comments"`
	Type                string               `json:"type"` // TICKET, EXCURSION, BUNDLE
	Modality            *Modality            `json:"modality"`
	Questions           []*PaxQuestion       `json:"questions"`
	Vouchers            []*Voucher           `json:"vouchers"`
	Content             *ActivityContent     `json:"content"`
	Paxes               []*PaxInfo           `json:"paxes"`
}

type Voucher struct {
	CustomerId string `json:"customerId"`
	Code       string `json:"code"`
	Language   string `json:"language"`
	Url        string `json:"url"`
	MimeType   string `json:"mimeType"`
}

type PaxQuestion struct {
	Question *Question `json:"question"`
	Answer   string    `json:"answer"`
}

type BundledService struct {
	Order               int                  `json:"order"`
	Activity            *BundleActivity      `json:"activity"`
	PayableName         string               `json:"payableName"`
	Comments            []*Comment2          `json:"comments"`
	ProviderInformation *ProviderInformation `json:"providerInformation"`
}

type Comment2 struct {
	Text string `json:"text"`
	Type string `json:"type"`
}

type BundleActivity struct {
	Code     string        `json:"code"`
	Name     string        `json:"name"`
	Type     string        `json:"type"`
	Modality *CodeNameData `json:"modality"`
}

type PickupData struct {
	PickupCode    string         `json:"pickupCode"`
	PickupName    string         `json:"pickupName"`
	HotelCode     string         `json:"hotelCode"`
	Time          time.Time      `json:"time"`
	OperationDate *OperationDate `json:"operationDate"`
}

type AgencyCommission struct {
	Percentage    float32 `json:"percentage"`
	Amount        float32 `json:"amount"`
	VatAmount     float32 `json:"vatAmount"`
	VatPercentage float32 `json:"vatPercentage"`
}

type ActivityContactInfo struct {
	Address    string   `json:"address"`
	PostalCode string   `json:"postalCode"`
	City       string   `json:"city"`
	Country    *Country `json:"country"`
	Telephone  string   `json:"telephone"`
}

type PaymentData struct {
	PaymentType      *PaymentType      `json:"paymentType"`
	InvoicingCompany *InvoicingCompany `json:"invoicingCompany"`
	Description      string            `json:"description"`
}

type InvoicingCompany struct {
	Code               string `json:"code"`
	Name               string `json:"name"`
	RegistrationNumber string `json:"registrationNumber"`
}

type PaymentType struct {
	Code string `json:"code"`
}

type Pickup struct {
	PickupPointCode string `json:"pickupPointCode"`
	Generic         bool   `json:"generic"`
	HotelCode       string `json:"hotelCode"`
}

type Holder struct {
	Surname     string   `json:"surname"`
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Email       string   `json:"email"`
	Address     string   `json:"address"`
	ZipCode     string   `json:"zipCode"`
	Telephones  []string `json:"telephones"`
	Mailing     bool     `json:"mailing"`
	MailUpdDate string   `json:"mailUpdDate"`
	Country     string   `json:"country"`
}

type ActivitySimple struct {
	RateKey          string    `json:"rateKey"`
	From             string    `json:"from"`
	To               string    `json:"to"`
	PreferedLanguage string    `json:"preferedLanguage,omitempty"`
	ServiceLanguage  string    `json:"serviceLanguage,omitempty"`
	Paxes            []*Pax    `json:"paxes,omitempty"`
	Answers          []*Answer `json:"answers"`
}

type Pax struct {
	Age     int    `json:"age"`
	Name    string `json:"name,omitempty"`
	Type    string `json:"type,omitempty"`
	Surname string `json:"surname,omitempty"`
}

type CodeNameData struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Hotel struct {
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	CategoryCode    string  `json:"categoryCode"`
	Latitude        float32 `json:"latitude"`
	Longitude       float32 `json:"longitude"`
	CountryCode     string  `json:"countryCode"`
	DestinationCode string  `json:"destinationCode"`
	ZoneCode        string  `json:"zoneCode"`
	Address         string  `json:"address"`
	PostalCode      string  `json:"postalCode"`
	Telephone       string  `json:"telephone"`
	Url             string  `json:"url"`
}

type SearchFilter struct {
	SearchFilterItems []*SearchFilterItem `json:"searchFilterItems"`
}

type SearchFilterItem struct {
	Type      string `json:"type"`
	Value     string `json:"value,omitempty"`
	Latitude  string `json:"latitude,omitempty"`
	Longitude string `json:"longitude,omitempty"`
}

type Pagination struct {
	ItemsPerPage int `json:"itemsPerPage"`
	Page         int `json:"page"`
	TotalItems   int `json:"totalItems,omitempty"`
}

type AuditData struct {
	ProcessTime float32   `json:"processTime"`
	Time        time.Time `json:"time"`
	ServerId    string    `json:"serverId"`
	Environment string    `json:"environment"`
}

type Activity struct {
	Code          string           `json:"code"`
	Name          string           `json:"name"`
	ActivityCode  string           `json:"activityCode"`
	Type          string           `json:"type"`
	CountryCode   string           `json:"countryCode"`
	Source        string           `json:"source"`
	Currency      string           `json:"currency"`
	Modalities    []*Modality      `json:"modalities"`
	Content       *ActivityContent `json:"content"`
	Order         int              `json:"order"`
	PaxAmounts    []*PaxAmount     `json:"amountsFrom"`
	CurrencyName  string           `json:"currencyName"`
	Country       *Country         `json:"country"`
	OperationDays []*CodeNameData  `json:"operationDays,omitempty"`
}

type Modality struct {
	Code                 string                `json:"code"`
	Name                 string                `json:"name"`
	Duration             *Duration             `json:"duration"`
	Questions            []*Question           `json:"questions"`
	Comments             []*ModalityComment    `json:"comments"`
	SupplierInformation  *SupplierInformation  `json:"supplierInformation"`
	ProviderInformation  *ProviderInformation  `json:"providerInformation"`
	DestinationCode      string                `json:"destinationCode"`
	RateCode             string                `json:"rateCode"`
	Rates                []*Rate               `json:"rates"`
	Languages            []*CodeNameData       `json:"languages"`
	Contract             *Contract             `json:"contract"`
	PaxAmount            []*PaxAmount          `json:"amountsFrom"`
	CancellationPolicies []*CancellationPolicy `json:"cancellationPolicies"`
	UniqueIdentifier     string                `json:"uniqueIdentifier"`
	AmountUnitType       string                `json:"amountUnitType"`
}

type Rate struct {
	RateCode    string        `json:"rateCode"`
	RateClass   string        `json:"rateClass"`
	Name        string        `json:"name"`
	RateDetails []*RateDetail `json:"rateDetails"`
}

type RateDetail struct {
	RateKey            string            `json:"rateKey"`
	RetrievePickupsKey string            `json:"retrievePickupsKey,omitempty"`
	OperationDates     []*OperationDate  `json:"operationDates"`
	Languages          []*CodeNameData   `json:"languages"`
	MinimumDuration    *Duration         `json:"minimumDuration"`
	MaximumDuration    *Duration         `json:"maximumDuration"`
	TotalAmount        *TotalAmount      `json:"totalAmount"`
	PaxAmounts         []*PaxAmount      `json:"paxAmounts"`
	AgencyCommission   *AgencyCommission `json:"agencyCommission"`
	Sessions           []*CodeNameData   `json:"sessions,omitempty"`
	Pickup             *ActivityPickup   `json:"pickup"`
}

type ActivityPickup struct {
	PickupName       string       `json:"pickupName"`
	ValidFrom        time.Time    `json:"validFrom"`
	ValidTo          time.Time    `json:"validTo"`
	ShortDescription string       `json:"shortDescription"`
	Description      string       `json:"description"`
	Geolocation      *Geolocation `json:"geolocation"`
	Time             string       `json:"time"`
	PickupPointCode  string       `json:"pickupPointCode"`
	Generic          bool         `json:"generic"`
	HotelCode        string       `json:"hotelCode"`
	HotelName        string       `json:"hotelName"`
}

type TotalAmount struct {
	Amount               float32 `json:"amount"`
	BoxOfficeAmount      float32 `json:"boxOfficeAmount"`
	MandatoryApplyAmount bool    `json:"mandatoryApplyAmount"`
}

type ModalityComment struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Contract struct {
	IncomingOffice int    `json:"incomingOffice"`
	Code           int    `json:"code"`
	Name           string `json:"name"`
}

type SupplierInformation struct {
	Name      string `json:"name"`
	VatNumber string `json:"vatNumber"`
}

type ProviderInformation struct {
	Name             string `json:"name"`
	BookingReference string `json:"bookingReference"`
}

type Duration struct {
	Value  float32 `json:"value"`
	Metric string  `json:"metric"`
}

type CancellationPolicy struct {
	DateFrom time.Time `json:"dateFrom"`
	Amount   float32   `json:"amount"`
}

type ActivityContentRequest struct {
	Codes        []*ActivityCode `json:"codes"`
	LanguageCode string          `json:"language"`
}

type ActivityCode struct {
	ActivityCode  string   `json:"activityCode"`
	ModalityCodes []string `json:"modalityCodes"`
}

type ActivityContentResponse struct {
	ActivitiesContent []*ActivityContent `json:"activitiesContent"`
}

type ActivityContent struct {
	Name                  string               `json:"name"`
	DetailedInfo          []string             `json:"detailedInfo"`
	FeatureGroups         []*FeatureGroup      `json:"featureGroups"`
	GuidingOptions        *GuidingOptions      `json:"guidingOptions"`
	ImportantInfo         []string             `json:"importantInfo"`
	Location              *Location            `json:"location"`
	Media                 *Media               `json:"media"`
	RedeemInfo            *RedeemInfo          `json:"redeemInfo"`
	Routes                []*Route             `json:"routes"`
	Scheduling            *Scheduling          `json:"scheduling"`
	SegmentationGroups    []*SegmentationGroup `json:"segmentationGroups"`
	ActivityFactsheetType string               `json:"activityFactsheetType"`
	ActivityCode          string               `json:"activityCode"`
	ModalityCode          string               `json:"modalityCode"`
	ModalityName          string               `json:"modalityName"`
	ContentId             string               `json:"contentId"`
	Description           string               `json:"description"`
	LastUpdate            string               `json:"lastUpdate"`
	Summary               string               `json:"summary"`
	//AdvancedTips          []*AdvancedTip       `json:"advancedTips"`
	Countries  []*Country `json:"countries"`
	Highligths []string   `json:"highligths"`
}

type PaxAmount struct {
	PaxType              string  `json:"paxType"`
	AgeFrom              int     `json:"ageFrom"`
	AgeTo                int     `json:"ageTo"`
	Amount               float32 `json:"amount"`
	BoxOfficeAmount      float32 `json:"boxOfficeAmount"`
	MandatoryApplyAmount bool    `json:"mandatoryApplyAmount"`
}

type Country struct {
	Code         string         `json:"code"`
	Name         string         `json:"name"`
	Destinations []*Destination `json:"destinations,omitempty"`
}

type Destination struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type FeatureGroup struct {
	GroupCode string         `json:"groupCode"`
	Included  []*FeatureItem `json:"included"`
	Excluded  []*FeatureItem `json:"excluded"`
}

type Location struct {
	EndPoints      []*LocationPoint `json:"endPoints"`
	StartingPoints []*LocationPoint `json:"startingPoints"`
}

type FeatureItem struct {
	FeatureType string `json:"featureType"`
	Description string `json:"description"`
}

type GuidingOptions struct {
	GuideType string `json:"guideType"`
	Included  bool   `json:"included"`
}

type LocationPoint struct {
	Type         string        `json:"type"`
	MeetingPoint *MeetingPoint `json:"meetingPoint"`
}

type MeetingPoint struct {
	Type        string       `json:"type"`
	Geolocation *Geolocation `json:"geolocation"`
	Address     string       `json:"address"`
	Country     *Country     `json:"country"`
	City        string       `json:"city"`
	Zip         string       `json:"zip"`
	Description string       `json:"description"`
}

type Media struct {
	Images []*Image `json:"images"`
}

type Image struct {
	VisualizationOrder int    `json:"visualizationOrder"`
	MimeType           string `json:"mimeType"`
	Language           string `json:"language"`
	Urls               []*Url `json:"urls"`
}

type Url struct {
	Dpi      int    `json:"dpi"`
	Height   int    `json:"height"`
	Width    int    `json:"width"`
	Resource string `json:"resource"`
	SizeType string `json:"sizeType"`
}

type RedeemInfo struct {
	Type           string     `json:"type"`
	DirectEntrance bool       `json:"directEntrance"`
	Comments       []*Comment `json:"comments"`
}

type Route struct {
	Duration    *Duration `json:"duration"`
	Description string    `json:"description"`
	TimeFrom    string    `json:"timeFrom"`
	TimeTo      string    `json:"timeTo"`
	Points      []*Point  `json:"points"`
}

type Point struct {
	Type            string           `json:"type"`
	Order           int              `json:"order"`
	Stop            bool             `json:"stop"`
	PointOfInterest *PointOfInterest `json:"pointOfInterest"`
}

type PointOfInterest struct {
	Type        string       `json:"type"`
	Geolocation *Geolocation `json:"geolocation"`
	Address     string       `json:"address"`
	Country     *Country     `json:"country"`
	City        string       `json:"city"`
	Zip         string       `json:"zip"`
	Description string       `json:"description"`
}

type Geolocation struct {
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
}

type Scheduling struct {
	Duration *Duration `json:"duration"`
	Opened   []*Opened `json:"opened"`
}

type Opened struct {
	OpeningTime string    `json:"openingTime"`
	CloseTime   string    `json:"closeTime"`
	WeekDays    []*string `json:"weekDays"`
}

type SegmentationGroup struct {
	Code     int        `json:"code"`
	Name     string     `json:"name"`
	Segments []*Segment `json:"segments"`
}

type Segment struct {
	Code int    `json:"code"`
	Name string `json:"name"`
}

type AdvancedTip struct {
}

type Comment struct {
	Description string `json:"description"`
}

type OperationDate struct {
	From                 string                `json:"from"`
	To                   string                `json:"to"`
	CancellationPolicies []*CancellationPolicy `json:"cancellationPolicies"`
}
