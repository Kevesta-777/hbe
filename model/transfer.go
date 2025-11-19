package model

import (
	"roomres/constants"
	"roomres/repository"
	"roomres/utils"
)

type TransferDestinationSearchRequest struct {
	Query string `json:"query"`
}

type GetTransferBookingRequest struct {
	BookingId string
}

type TransferSearchRequest struct {
	FromType   string `json:"FromType"`
	FromCode   string `json:"FromCode"`
	FromCode2  string `json:"FromCode2"`
	ToType     string `json:"ToType"`
	ToCode     string `json:"ToCode"`
	ToCode2    string `json:"ToCode2"`
	TravelTime string `json:"TravelTime"`
	ReturnTime string `json:"ReturnTime"`
	Adults     int    `json:"Adults"`
	Children   int    `json:"Children"`
	Infants    int    `json:"Infants"`
	IsReturn   bool   `json:"IsReturn"`

	MaxPrice float32 `json:"MaxPrice"`
	MinPrice float32 `json:"MinPrice"`

	PageIndex int `json:"PageIndex"`
	PageSize  int `json:"PageSize"`
}

type TransferSearchResponse struct {
	Search     *TransferSearchHeader `json:"search"`
	Travelling *Travelling           `json:"travelling"`
	Error      interface{}           `json:"errors"`
}

type TransferSearchHeader struct {
	FromCode      string `json:"fromcode"`
	FromName      string `json:"fromname"`
	FromProperty  string `json:"fromproperty"`
	FromDetails   string `json:"fromdetails"`
	ToType        string `json:"totype"`
	ToCode        string `json:"tocode"`
	ToProperty    string `json:"toproperty"`
	ToDetails     string `json:"todetails"`
	ToName        string `json:"toname"`
	Travelling    string `json:"travelling"`
	Adults        string `json:"adults"`
	Children      string `json:"children"`
	Infants       string `json:"infants"`
	CancelPolicy  string `json:"cancelpolicy"`
	AllowBookHold bool   `json:"allow_book_hold"`
}

type Travelling struct {
	Products []*Product `json:"products"`
}

type Product struct {
	General    *GeneralSearch `json:"general"`
	Pricing    *PricingSearch `json:"pricing"`
	ProductRef string         `json:"ref"`
}

type ProductRef struct {
	ProviderTotal string `json:"pt"`
}

type GeneralSearch struct {
	ProductId     int    `json:"productid"`
	BookingTypeId int    `json:"bookingtypeid"`
	TransferTime  int    `json:"transfertime"`
	ProductTypeId int    `json:"producttypeid"`
	MinPax        int    `json:"minpax"`
	MaxPax        int    `json:"maxpax"`
	PerPerson     int    `json:"perperson"`
	Luggage       int    `json:"luggage"`
	ProductType   string `json:"producttype"`
	Description   string `json:"description"`

	ProductImage string `gorm:"-" json:"productimage"`
}

type PricingSearch struct {
	OldPrice         string           `json:"oldprice"`
	Price            string           `json:"price"`
	Currency         string           `json:"currency"`
	CarbonOffset     string           `json:"carbonoffset"`
	TransactionFees  *Transactionfees `json:"transactionfees,omitempty"`
	Prices           interface{}      `json:"prices,omitempty"`
	Extras           []*Extra         `json:"extras,omitempty"`
	LoyaltyPoints    float32          `json:"loyaltyPoints"`
	PromotionMessage string           `json:"promotionMessage"`
}

type Price struct {
	Type        string `json:"type"`
	TypeCode    string `json:"typecode"`
	Description string `json:"description"`
	Units       string `json:"units"`
	OldPrice    string `json:"oldprice"`
	Price       string `json:"price"`
	NetPrice    string `json:"netprice"`
	TotalPrice  string `json:"totalprice"`
}

type Transactionfees struct {
	Visa            int `json:"visa"`
	Mastercard      int `json:"mastercard"`
	Maestro         int `json:"maestro"`
	Visadebit       int `json:"visadebit"`
	Mastercarddebit int `json:"mastercarddebit"`
	Amex            int `json:"amex"`
	Paypal          int `json:"paypal"`
}

type Extra struct {
	Type     string `json:"type"`
	TypeCode string `json:"typecode"`
	Price    string `json:"price"`
	Units    int    `json:"units"`
}

type GetAllRoutesRequest struct {
	Type string `json:"type"`
	Code string `json:"code"`
}

type GetAllRoutesResponse struct {
	Destinations []*RouteDestination `json:"destinations"`
}

type TransferDestinations struct {
	Destinations []*TransferDestination `json:"destinations"`
}

type TransferDestination struct {
	DestinationType  string             `json:"destinationtype"`
	DestinationName  string             `json:"destinationname"`
	DestinationCodes []*DestinationCode `json:"destinationcodes"`
}

type DestinationCode struct {
	DestinationTypeCode string `json:"destinationtypecode"`
	DestinationCode     string `json:"destinationcode"`
}

type RouteDestination struct {
	Type   string   `json:"type"`
	Code   string   `json:"code"`
	Name   string   `json:"name"`
	Routes []*Route `json:"routes"`
}

type Route struct {
	AirportId   int    `json:"airportid"`
	ResortId    int    `json:"resortid"`
	AirportName string `json:"airportname"`
	ResortName  string `json:"resortname"`
}

type TransferBookingRequest struct {
	HotelId       int    `json:"hotelId"`
	PickupOneway  string `json:"pickupOneway"`
	ItineraryId   int    `json:"itineraryId"`
	ItineraryCode string `json:"itineraryCode"`

	Request         *BookingRequestBody `json:"request"`
	Response        *BookingRequestBody `json:"response"`
	UseTemplate     bool                `json:"useTemplate"`
	GuestTotalPrice float32             `json:"guestTotalPrice"`
}

func (m *TransferBookingRequest) GetResponse() *BookingRequestBody {
	if m == nil {
		return nil
	}
	return m.Response
}

type TransferCouponRequest struct {
	BookingId int `json:"bookingId"`
}

type TransferConfirmRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ItineraryId int `json:"itineraryId"`
	BookingId   int `json:"bookingId"`
}

type HolidayTaxisTransferBookingRequest struct {
	Request *BookingRequestBody `json:"request"`
}

type TransferBookingResponse struct {
	Booking *Booking    `json:"booking"`
	Error   interface{} `json:"errors"`
}

func (m *TransferBookingResponse) GetBooking() *Booking {
	if m == nil {
		return nil
	}
	return m.Booking
}

type TransferBookingUpdateRequest struct {
	Request *BookingUpdateRequestBody `json:"request"`
}

type BookingRequestBody struct {
	General   *GeneralBooking `json:"general,omitempty"`
	Contact   *Contact        `json:"contact,omitempty"`
	Pricing   *PricingBooking `json:"pricing,omitempty"`
	Transfers []*Transfer     `json:"transfers,omitempty"`
	Payment   *Payment        `json:"payment,omitempty"`
	Ref       string          `json:"ref"`
}

func (m *BookingRequestBody) GetTransfer() *Transfer {
	if m == nil {
		return nil
	}
	if m.Transfers == nil {
		return nil
	}
	return m.Transfers[0]
}

type Booking struct {
	General   *GeneralBooking `json:"general,omitempty"`
	Contact   *Contact        `json:"contact,omitempty"`
	Pricing   *PricingBooking `json:"pricing,omitempty"`
	Transfers []*Transfer     `json:"transfers,omitempty"`
}

func (m *Booking) GetTransfer() *Transfer {
	if m == nil {
		return nil
	}
	return m.Transfers[0]
}

type BookingUpdateRequestBody struct {
	Note      string      `json:"note"`
	Contact   *Contact    `json:"contact,omitempty"`
	Transfers []*Transfer `json:"transfers,omitempty"`
}

type GeneralBooking struct {
	AffiliateCode    string `json:"affiliatecode"`
	BookingReference string `json:"bookingreference"`
	BookingStatusId  int    `json:"bookingstatusid"`
	OrderReference   string `json:"orderreference"`
	NoTransfers      int    `json:"notransfers"`
	PaymentType      string `json:"paymenttype"`
	DateEntered      string `json:"dateentered"`
	PdfVoucher       string `json:"pdf_voucher"`
	HtmlVoucher      string `json:"html_voucher"`
	Agency           string `json:"agency"`
	Clerk            string `json:"clerk"`
}

type Contact struct {
	Email     string `json:"email"`
	Title     string `json:"title"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Telephone string `json:"telephone"`
}

type PricingBooking struct {
	SalePrice      string   `json:"saleprice"`
	Currency       string   `json:"currency"`
	NetPrice       string   `json:"netprice"`
	TotalPrice     string   `json:"totalprice"`
	TransactionFee string   `json:"transactionfee"`
	CarbonOffset   string   `json:"carbonoffset"`
	OptionalExtras string   `json:"optionalextras"`
	CreditAmount   string   `json:"creditamount"`
	Prices         []*Price `json:"prices,omitempty"`
}

type Transfer struct {
	TransferOrder      int             `json:"transferorder"`
	TransferId         int             `json:"transferid"`
	TransferStatus     string          `json:"transferstatus"`
	DateBooked         string          `json:"datebooked"`
	DateAmended        string          `json:"dateamended"`
	DateCancelled      string          `json:"datecancelled"`
	ProductId          int             `json:"productid"`
	BookingTypeId      int             `json:"bookingtypeid"`
	ProductType        string          `json:"producttype"`
	Transferimage      string          `json:"transferimage"`
	ProductCategory    string          `json:"productcategory"`
	ProductTypeId      int             `json:"producttypeid"`
	TransportProvider  string          `json:"transportprovider"`
	TransferTime       int             `json:"transfertime"`
	Saleprice          string          `json:"saleprice"`
	NoAdults           int             `json:"noadults"`
	NoChildren         int             `json:"nochildren"`
	NoInfants          int             `json:"noinfants"`
	NoPax              int             `json:"nopax"`
	MinPax             int             `json:"minpax"`
	MaxPax             int             `json:"maxpax"`
	Luggage            int             `json:"luggage"`
	FromDetails        *LocationDetail `json:"fromdetails,omitempty"`
	ToDetails          *LocationDetail `json:"todetails,omitempty"`
	Instructions       *Instructions   `json:"instructions,omitempty"`
	ProductDescription string          `json:"productdescription"`
	Extras             []*Extra        `json:"extras,omitempty"`
	Note               string          `json:"note"`
	ProductImage       string          `gorm:"-" json:"productimage"`
}

// GetFromDetails
func (m *Transfer) GetFromDetails() *LocationDetail {
	if m == nil {
		return nil
	}
	return m.FromDetails
}

// GetToDetails
func (m *Transfer) GetToDetails() *LocationDetail {
	if m == nil {
		return nil
	}
	return m.ToDetails
}

func (m *Transfer) GetInstructions() *Instructions {
	if m == nil {
		return nil
	}
	return m.Instructions
}

func (m *Transfer) GetTransportProvider() *string {
	if m == nil {
		return nil
	}
	return &m.TransportProvider
}

func (m *Transfer) GetLuggage() *int {
	if m == nil {
		return nil
	}
	return &m.Luggage
}

type LocationDetail struct {
	CodeType      string                 `json:"codetype"`
	Category      string                 `json:"category"`
	Code          string                 `json:"code"`
	Code2         string                 `json:"code2,omitempty"`
	Id            int                    `json:"id"`
	Name          string                 `json:"name"`
	Flight        *FlightLocation        `json:"flight,omitempty"`
	Accommodation *AccommodationLocation `json:"accommodation,omitempty"`
	Cruise        *CruiseLocation        `json:"cruise,omitempty"`
	Bus           *BusLocation           `json:"bus,omitempty"`
	Train         *TrainLocation         `json:"train,omitempty"`
}

type LocationSpecificDetail interface {
	GetIdentifier() interface{}
	GetRendevousTime() string
	GetLocationType() string
}

func (m *LocationDetail) GetFlight() *FlightLocation {
	if m == nil {
		return nil
	}
	return m.Flight
}

func (m *LocationDetail) GetCruise() *CruiseLocation {
	if m == nil {
		return nil
	}
	return m.Cruise
}

func (m *LocationDetail) GetAccommodation() *AccommodationLocation {
	if m == nil {
		return nil
	}
	return m.Accommodation
}

func (m *LocationDetail) GetSubLocation() (LocationSpecificDetail, int) {
	//only implemented for Flight, Accommodation, and Cruise
	if m.GetAccommodation() != nil {
		return m.GetAccommodation(), constants.TransferTypeEnum_ACCOMODATION
	} else if m.GetFlight() != nil {
		return m.GetFlight(), constants.TransferTypeEnum_FLIGHT
	} else if m.GetCruise() != nil {
		return m.GetCruise(), constants.TransferTypeEnum_CRUISE
	} else {
		return nil, -1
	}
}

func (m *LocationDetail) GetName() string {

	if m.Flight != nil {
		return m.Name
	} else if m.Cruise != nil {
		return m.Name
	} else {
		return m.Accommodation.Name + "," + m.Accommodation.AddressLine1 + "," + m.Accommodation.AddressLine2 + "," + m.Accommodation.AddressLine3
	}
}

func (m *LocationDetail) GetSummaryName() string {

	if m.Flight != nil {
		return m.Name
	} else if m.Cruise != nil {
		return m.Name
	} else {
		return m.Accommodation.Name + "," + m.Accommodation.AddressLine1
	}
}

type FlightLocation struct {
	ArrivalDateTime    string `json:"arrivaldatetime,omitempty"`
	DepartureDateTime  string `json:"departuredatetime,omitempty"`
	FlightNumber       string `json:"flightnumber"`
	Terminal           string `json:"terminal"`
	OriginAirport      string `json:"originairport"`
	DestinationAirport string `json:"destinationairport"`
}

func (m *FlightLocation) GetArrivalDateTime() *string {
	if m == nil || m.ArrivalDateTime == "" {
		return nil
	}
	return &m.ArrivalDateTime
}

func (m *FlightLocation) GetDepartureDateTime() *string {
	if m == nil || m.DepartureDateTime == "" {
		return nil
	}
	return &m.DepartureDateTime
}

func (m *FlightLocation) GetFlightNumber() *string {
	if m == nil {
		return nil
	}
	return &m.FlightNumber
}

func (m *FlightLocation) GetIdentifier() interface{} {
	if m == nil {
		return nil
	}
	return m.GetFlightNumber()
}
func (m *FlightLocation) GetRendevousTime() string {
	if m == nil {
		return ""
	}
	time, _ := utils.Coalesce(m.GetArrivalDateTime(), m.GetDepartureDateTime())
	return utils.Ternary(time != nil, *time, "")
}
func (m *FlightLocation) GetLocationType() string {
	if m == nil {
		return ""
	}
	return "Flight Number"
}

type CruiseLocation struct {
	ShipName          string `json:"shipname"`
	CruiseLine        string `json:"cruiseline"`
	CruiseTerminal    string `json:"cruiseterminal"`
	ArrivalDateTime   string `json:"arrivaldatetime,omitempty"`   //possibly depracated, consider removing.
	DepartureDateTime string `json:"departuredatetime,omitempty"` //possibly depracated, consider removing.
	PickUpDateTime    string `json:"pickupdatetime,omitempty"`
}

func (m *CruiseLocation) GetArrivalDateTime() *string {
	if m == nil {
		return nil
	} else if m.PickUpDateTime != "" {
		return &m.PickUpDateTime
	} else if m.ArrivalDateTime != "" {
		return &m.ArrivalDateTime
	} else {
		return nil
	}
}

func (m *CruiseLocation) GetArrivalDateTimeStr() string {
	empty := ""
	arrival, _ := utils.Coalesce(m.GetArrivalDateTime(), &empty)
	return *(arrival)
}

func (m *CruiseLocation) GetDepartureDateTime() *string {
	if m == nil {
		return nil
	} else if m.PickUpDateTime == "" {
		return &m.PickUpDateTime
	} else if m.DepartureDateTime != "" {
		return &m.DepartureDateTime
	} else {
		return nil
	}
}

func (m *CruiseLocation) GetDepartureDateTimeStr() string {
	empty := ""
	departure, _ := utils.Coalesce(m.GetDepartureDateTime(), &empty)
	return *(departure)
}

func (m *CruiseLocation) GetShipName() *string {
	if m == nil {
		return nil
	}
	return &m.ShipName
}

func (m *CruiseLocation) GetIdentifier() interface{} {
	if m == nil {
		return nil
	}
	return m.GetShipName()
}
func (m *CruiseLocation) GetRendevousTime() string {
	if m == nil {
		return ""
	}
	time, _ := utils.Coalesce(m.GetDepartureDateTime(), m.GetArrivalDateTime())
	return utils.Ternary(time == nil, "", *time)
}

func (m *CruiseLocation) GetLocationType() string {
	if m == nil {
		return ""
	}
	return "Ship Name"
}

type BusLocation struct {
	BusNumber         string `json:"busnumber"`
	ArrivalDateTime   string `json:"arrivaldatetime,omitempty"`
	DepartureDateTime string `json:"departuredatetime,omitempty"`
}

type TrainLocation struct {
	TrainNumber       string `json:"trainnumber"`
	ArrivalDateTime   string `json:"arrivaldatetime,omitempty"`
	DepartureDateTime string `json:"departuredatetime,omitempty"`
}

type AccommodationLocation struct {
	Code           string `json:"code"` //hotel id
	CodeType       string `json:"codetype"`
	Name           string `json:"name"`
	AddressLine1   string `json:"addressline1"`
	AddressLine2   string `json:"addressline2"`
	AddressLine3   string `json:"addressline3"`
	Tel            string `json:"tel"`
	PickupDateTime string `json:"pickupdatetime,omitempty"`
}

func (m *AccommodationLocation) GetPickupDateTime() *string {
	if m == nil || m.PickupDateTime == "" {
		return nil
	}
	return &m.PickupDateTime
}

func (m *AccommodationLocation) GetAccommodationName() []*string {
	if m == nil {
		return nil
	}
	return []*string{&m.Name, &m.AddressLine1, &m.AddressLine2, &m.AddressLine3}
}

func (m *AccommodationLocation) GetIdentifier() interface{} {
	if m == nil {
		return nil
	}
	return m.GetAccommodationName()
}

func (m *AccommodationLocation) GetRendevousTime() string {
	if m == nil || m.GetPickupDateTime() == nil {
		return ""
	}
	return *m.GetPickupDateTime()
}

func (m *AccommodationLocation) GetLocationType() string {
	if m == nil {
		return ""
	}
	return "Accommodation"
}

type Instructions struct {
	ReConfirmationTel   string `json:"reconfirmationtel"`
	EmergencyTel        string `json:"emergencytel"`
	HoursMonFri         string `json:"hoursmonfri"`
	HourSat             string `json:"hoursat"`
	HoursSun            string `json:"hourssun"`
	UkEmergencyTel      string `json:"ukemergencytel"`
	AirportMap          string `json:"airportmap"`
	Instruction         string `json:"instruction"`
	InstructionNoMarkup string `json:"instructionnomarkup"`
}

func (m *Instructions) GetInstruction() *string {
	if m == nil {
		return nil
	}
	return &m.Instruction
}

func (m *Instructions) GetReconfirmationTel() *string {
	if m == nil {
		return nil
	}
	return &m.ReConfirmationTel
}

func (m *Instructions) GetEmergencyTel() *string {
	if m == nil {
		return nil
	}
	return &m.EmergencyTel
}

type Payment struct {
	Title        string `json:"title"`
	Forename     string `json:"forename"`
	Surname      string `json:"surname"`
	AddressLine1 string `json:"addressline1"`
	AddressLine2 string `json:"addressline2"`
	PostCode     string `json:"postcode"`
	Card         *Card  `json:"card,omitempty"`
}

type Card struct {
	CardType   string `json:"cardtype"`
	CardNumber string `json:"cardnumber"`
	Cv2        string `json:"cv2"`
	NameOnCard string `json:"nameoncard"`
	ExpiryDate string `json:"expirydate"`
}

type TransferBookingCancelRequest struct {
	BookingReference string
	TransferId       string
}

type TransferBookingCancellationRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ItineraryId int `json:"itineraryId"`
	BookingId   int `json:"bookingId"`
}

type TransferBookingDeleteRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ItineraryId int `json:"itineraryId"`
	BookingId   int `json:"bookingId"`
}

type TransferBookingCancelRequestInternal struct {
	AgencyId  int `json:"agencyId"`
	UserId    int `json:"userId"`
	BookingId int `json:"bookingId"`
}

type TransferBookingResult struct {
	TransferBooking *repository.TransferBooking
	Transfers       []*Transfer
	Error           string
}

type GetAirportsByCountryRequest struct {
	CountryCode string `json:"countryCode"`
}

type GetAirportByAirportCodeRequest struct {
	AirportCode string `json:"airportCode"`
}

type GetLocationRequest struct {
	Query          string            `json:"query"`
	PickupLocation *TransferLocation `json:"pickupLocation"`
}

type GetLocationResponse struct {
	Results  []*TransferLocation `json:"results"`
	RowCount int                 `json:"rowsCount"`
}

type TransferLocation struct {
	Name                   string      `json:"name"`
	Latitude               interface{} `json:"latitude"`
	Longitude              interface{} `json:"longitude"`
	RegionCode             string      `json:"regionCode"`
	RegionName             string      `json:"regionName"`
	CountryCode            string      `json:"countrycode"`
	CountryName            string      `json:"countryName"`
	Value                  string      `json:"value"`
	FeatureCode            int         `json:"featureCode"`
	ResortId               interface{} `json:"resortid"`
	Label                  string      `json:"label"`
	AirportId              int         `json:"airportid"`
	GatewaytypeId          int         `json:"gatewaytypeid"`
	Airportgatewaytypecode string      `json:"airportgatewaytypecode"`
	Resortgatewaytypecode  string      `json:"resortgatewaytypecode"`
}

type GetLocationRequest2 struct {
	Query          string                           `json:"query"`
	PickupLocation *repository.TransferDestination2 `json:"pickupLocation"`
}

type TransferSupplierDiff struct {
	Attrib string      `json:"attrib"`
	Ours   interface{} `json:"ours"`
	Theirs interface{} `json:"theirs"`
}
