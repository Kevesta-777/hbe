package holidaytaxis

type LOCATION_TYPE string
type PRICING_UNIT_TYPE string
type CARD_TYPE string
type TRANSFER_STATUS_TYPE string
type PROD_CAT_TYPE string
type PAYMENT_TYPE string
type PAYMENT_TYPE_CODE string
type PRICE_TYPE string

const (
	LOCATION_AIR   LOCATION_TYPE = "AIR"
	LOCATION_PRN   LOCATION_TYPE = "PRN"
	LOCATION_STN   LOCATION_TYPE = "STN"
	LOCATION_BUS   LOCATION_TYPE = "BUS"
	LOCATION_RST   LOCATION_TYPE = "RST"
	LOCATION_IANA  LOCATION_TYPE = "IANA"
	LOCATION_GIATA LOCATION_TYPE = "GIATA"
	LOCATION_IFF   LOCATION_TYPE = "IFF"
	LOCATION_TTI   LOCATION_TYPE = "TTI"
	LOCATION_GEO   LOCATION_TYPE = "GEO"
)

const (
	PRICING_UNIT_ADULT   PRICING_UNIT_TYPE = "ADULT"
	PRICING_UNIT_CHILD   PRICING_UNIT_TYPE = "CHILD"
	PRICING_UNIT_INFANT  PRICING_UNIT_TYPE = "INFANT"
	PRICING_UNIT_VEHICLE PRICING_UNIT_TYPE = "VEHICLE"
)

const (
	CARD_VISA            CARD_TYPE = "visa"
	CARD_MASTERCARD      CARD_TYPE = "mastercard"
	CARD_MAESTRO         CARD_TYPE = "maestro"
	CARD_VISADEBIT       CARD_TYPE = "visadebit"
	CARD_MASTERCARDDEBIT CARD_TYPE = "mastercarddebit"
	CARD_AMEX            CARD_TYPE = "amex"
)

const (
	TRANSFER_STATUS_PCON TRANSFER_STATUS_TYPE = "PCON"
	TRANSFER_STATUS_ACON TRANSFER_STATUS_TYPE = "ACON"
	TRANSFER_STATUS_PAMM TRANSFER_STATUS_TYPE = "PAMM"
	TRANSFER_STATUS_AAMM TRANSFER_STATUS_TYPE = "AAMM"
	TRANSFER_STATUS_PCAN TRANSFER_STATUS_TYPE = "PCAN"
	TRANSFER_STATUS_ACAN TRANSFER_STATUS_TYPE = "ACAN"
	TRANSFER_STATUS_PPAY TRANSFER_STATUS_TYPE = "PPAY"
	TRANSFER_STATUS_PINF TRANSFER_STATUS_TYPE = "PINF"
)

const (
	PROD_CAT_SHUTTLE        PROD_CAT_TYPE = "Shuttle"
	PROD_CAT_TAXI           PROD_CAT_TYPE = "Taxi"
	PROD_CAT_MINIBUS        PROD_CAT_TYPE = "Minibus"
	PROD_CAT_COACH          PROD_CAT_TYPE = "Coach"
	PROD_CAT_LUXURY         PROD_CAT_TYPE = "Luxury"
	PROD_CAT_GREEN          PROD_CAT_TYPE = "Green"
	PROD_CAT_WHEELCHAIR     PROD_CAT_TYPE = "Wheelchair Adapted"
	PROD_CAT_NON_REFUNDABLE PROD_CAT_TYPE = "Non Refundable"
)

const (
	PAYMENT_CARD                 PAYMENT_TYPE = "Card"
	PAYMENT_ELV                  PAYMENT_TYPE = "ELV"
	PAYMENT_PAYPAL               PAYMENT_TYPE = "Paypal"
	PAYMENT_LODGED_CARD          PAYMENT_TYPE = "Lodged Card"
	PAYMENT_INVOICE_DIRECT_DEBIT PAYMENT_TYPE = "Invoice/Direct Debit"
)

const (
	PAYMENT_CODE_INV  PAYMENT_TYPE_CODE = "INV"
	PAYMENT_CODE_CARD PAYMENT_TYPE_CODE = "CARD"
	PAYMENT_CODE_ELV  PAYMENT_TYPE_CODE = "ELV"
)

const (
	PRICE_AD  PRICE_TYPE = "AD"
	PRICE_AD2 PRICE_TYPE = "AD2"
	PRICE_AD3 PRICE_TYPE = "AD3"
	PRICE_ADA PRICE_TYPE = "ADA"
	PRICE_CH  PRICE_TYPE = "CH"
	PRICE_CH1 PRICE_TYPE = "CH1"
	PRICE_CHA PRICE_TYPE = "CHA"
	PRICE_IN  PRICE_TYPE = "IN"
	PRICE_VEH PRICE_TYPE = "VEH"
	PRICE_BAS PRICE_TYPE = "BAS"
	PRICE_CHS PRICE_TYPE = "CHS"
	PRICE_CWS PRICE_TYPE = "CWC"
	PRICE_BBX PRICE_TYPE = "BBX"
	PRICE_EXS PRICE_TYPE = "EXS"
	PRICE_GCS PRICE_TYPE = "GCS"
	PRICE_PUC PRICE_TYPE = "PUC"
	PRICE_SCO PRICE_TYPE = "SCO"
	PRICE_SKE PRICE_TYPE = "SKE"
	PRICE_SUE PRICE_TYPE = "SUE"
	PRICE_WLF PRICE_TYPE = "WLF"
)

type SearchResponse struct {
	Search     *SearchHeader `json:"search"`
	travelling *Travelling   `json:"travelling"`
}

type SearchHeader struct {
	FromCode     string `json:"fromcode"`
	FromName     string `json:"fromname"`
	FromProperty string `json:"fromproperty"`
	FromDetails  string `json:"fromdetails"`
	ToType       string `json:"totype"`
	ToCode       string `json:"tocode"`
	ToProperty   string `json:"toproperty"`
	ToDetails    string `json:"todetails"`
	ToName       string `json:"toname"`
	Travelling   string `json:"travelling"`
	Adults       string `json:"adults"`
	Children     string `json:"children"`
	Infants      string `json:"infants"`
}

type Travelling struct {
	Products []*Product `json:"products"`
}

type Product struct {
	General *GeneralSearch `json:"general"`
	Pricing *PricingSearch `json:"pricing"`
}

type GeneralSearch struct {
	ProductId     int    `json:"productid"`
	BookingTypeId int    `json:"bookingtypeid"`
	TransferTime  int    `json:"transfertime"`
	ProductTypeId int    `json:"producttypeid"`
	MinPax        string `json:"minpax"`
	MaxPax        string `json:"maxpax"`
	PerPerson     int    `json:"perperson"`
	ProductType   string `json:"producttype"`
	Description   string `json:"description"`
}

type PricingSearch struct {
	OldPrice        string           `json:"oldprice"`
	Price           string           `json:"price"`
	Currency        string           `json:"currency"`
	CarbonOffset    string           `json:"carbonoffset"`
	TransactionFees *Transactionfees `json:"transactionfees"`
	Prices          []*Price         `json:"prices"`
	Extras          []*Extra         `json:"extras"`
}

type Price struct {
	Type        string `json:"type"`
	Typecode    string `json:"typecode"`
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

type BookingRequest struct {
	Request *BookingRequestBody `json:"request"`
}

type BookingResponse struct {
	Booking *Booking `json:"booking"`
}

type BookingUpdateRequest struct {
	Request *BookingUpdateRequestBody `json:"request"`
}

type BookingRequestBody struct {
	General   *GeneralBooking `json:"General"`
	Contact   *Contact        `json:"Contact"`
	Pricing   *PricingBooking `json:"Pricing"`
	Transfers []*Transfer     `json:"Transfers"`
	Payment   *Payment        `json:"Payment"`
}

type Booking struct {
	General   *GeneralBooking `json:"General"`
	Contact   *Contact        `json:"Contact"`
	Pricing   *PricingBooking `json:"Pricing"`
	Transfers []*Transfer     `json:"Transfers"`
}

type BookingUpdateRequestBody struct {
	Note      string      `json:"note"`
	Contact   *Contact    `json:"Contact"`
	Transfers []*Transfer `json:"Transfers"`
}

type GeneralBooking struct {
	AffiliateCode    string `json:"affiliatecode"`
	BookingReference string `json:"bookingreference"`
	BookingStatusId  int    `json:"bookingstatusid"`
	OrderReference   string `json:"orderreference"`
	NoTransfers      string `json:"notransfers"`
	PaymentType      string `json:"paymenttype"`
	Dateentered      string `json:"dateentered"`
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
	Prices         []*Price `json:"prices"`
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
	FromDetails        *LocationDetail `json:"fromdetails"`
	ToDetails          *LocationDetail `json:"todetails"`
	instructions       *Instructions   `json:"instructions"`
	ProductDescription string          `json:"productdescription"`
	Extras             []*Extra        `json:"extras"`
	Note               string          `json:"note"`
}

type LocationDetail struct {
	CodeType      string                 `json:"codetype"`
	Category      string                 `json:"category"`
	Code          string                 `json:"code"`
	Id            int                    `json:"id"`
	Name          string                 `json:"name"`
	Flight        *FlightLocation        `json:"flight"`
	Accommodation *AccommodationLocation `json:"accommodation"`
	Cruise        *CruiseLocation        `json:"cruise"`
	Bus           *BusLocation           `json:"bus"`
	Train         *TrainLocation         `json:"train"`
}
type FlightLocation struct {
	ArrivalDateTime    string `json:"arrivaldatetime"`
	DepartureDateTime  string `json:"departuredatetime"`
	FlightNumber       string `json:"flightnumber"`
	Terminal           string `json:"terminal"`
	OriginAirport      string `json:"originairport"`
	DestinationAirport string `json:"destinationairport"`
}
type CruiseLocation struct {
	ShipName          string `json:"shipname"`
	CruiseLine        string `json:"cruiseline"`
	CruiseTerminal    string `json:"cruiseterminal"`
	ArrivalDateTime   string `json:"arrivaldatetime"`
	DepartureDateTime string `json:"departuredatetime"`
}
type BusLocation struct {
	BusNumber         string `json:"busnumber"`
	ArrivalDateTime   string `json:"arrivaldatetime"`
	DepartureDateTime string `json:"departuredatetime"`
}

type TrainLocation struct {
	TrainNumber       string `json:"trainnumber"`
	ArrivalDateTime   string `json:"arrivaldatetime"`
	DepartureDateTime string `json:"departuredatetime"`
}

type AccommodationLocation struct {
	Name           string `json:"name"`
	AddressLine1   string `json:"addressline1"`
	AddressLine2   string `json:"addressline2"`
	AddressLine3   string `json:"addressline3"`
	Tel            string `json:"tel"`
	pickupdatetime string `json:"pickupdatetime"`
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

type Extra struct {
	Type     string `json:"type"`
	TypeCode string `json:"typecode"`
	Price    string `json:"price"`
	Units    int    `json:"units"`
}

type Payment struct {
	Title        string `json:"title"`
	Forename     string `json:"forename"`
	Surname      string `json:"surname"`
	AddressLine1 string `json:"addressline1"`
	AddressLine2 string `json:"addressline2"`
	PostCode     string `json:"postcode"`
	Card         *Card  `json:"card"`
}

type Card struct {
	CardType   string `json:"cardtype"`
	CardNumber string `json:"cardnumber"`
	Cv2        string `json:"cv2"`
	NameOnCard string `json:"nameoncard"`
	ExpiryDate string `json:"expirydate"`
}

type Destinations struct {
	Destinations []*Destination `json:"destinations"`
}

type Destination struct {
	DestinationType  string             `json:"destinationtype"`
	DestinationName  string             `json:"destinationname"`
	DestinationCodes []*DestinationCode `json:"destinationcodes"`
}

type DestinationCode struct {
	DestinationTypeCode string `json:"destinationtypecode"`
	DestinationCode     string `json:"destinationcode"`
}

type RoutesResponse struct {
	Destinations []*RouteData `json:"destinations"`
}

type RouteData struct {
	Type   string   `json:"type"`
	Code   string   `json:"code"`
	Name   string   `json:"name"`
	Routes []*Route `json:"routes"`
}

type Route struct {
	AirportId   string `json:"airportid"`
	ResortId    string `json:"resortid"`
	AirportName string `json:"airportname"`
	ResortName  string `json:"resortname"`
}
