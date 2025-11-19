package models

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

type TransferProviderSettings struct {
	ProviderId int
	UserName   string
	SecretKey  string
	SiteId     string
	ApiKey     string

	ProfileCurrency string
	ProfileCountry  string

	AuthEndPoint       string
	AuthRefreshEndPont string
	ServiceEndPoint    string

	Metadata string

	SearchEndPoint              string
	BookingEndPoint             string
	BookingCancellationEndPoint string
	BookingDetailsEndpoint      string
	BookingUpdateEndpoint       string

	TransfersPerBatch int
	NumberOfThreads   int
	SmartTimeout      int

	CreditCardInfo *CreditCardInfo
}
/*

type ITransferBookingProvider interface {
	Init()
	//SearchRequest(transferSearchRequest *model.TransferSearchRequest) *model.TransferSearchResponse
	MakeBooking(bookingRequest *BookingRequest) *BookingResponse
	CancelBooking(bookingCancelRequest *BookingCancelRequest) *BookingCancelResponse
	GetBookingInfo(request *BookingInfoRequest) *BookingInfoResponse
	UpdateBooking(request *BookingInfoRequest) *BookingInfoResponse
}
*/