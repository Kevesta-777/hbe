package rapid

import "roomres/hbemodels/models"

type RapidSettings struct {
	ProviderId int `json:"ProviderId"`
	//BaseEndPoint               string                    `json:"BaseEndPoint"`
	HotelsPerBatch             int                    `json:"HotelsPerBatch"`
	NumberOfThreads            int                    `json:"NumberOfThreads"`
	SmartTimeout               int                    `json:"SmartTimeout"`
	SearchEndPoint             string                 `json:"SearchEndPoint"`
	NonStaticSearchEndPoint    string                 `json:"NonStaticSearchEndPoint"`
	PreBookingEndPoint         string                 `json:"PreBookEndPoint"`
	BookingEndPoint            string                 `json:"BookingConfirmationEndPoint"`
	BookingCancelEndPoint      string                 `json:"BookingCancellationEndPoint"`
	BookingInformationEndPoint string                 `json:"BookingInformationEndPoint"`
	PropertyEndPoint           string                 `json:"PropertyEndPoint"`
	ApiKey                     string                 `json:"ApiKey"`
	SharedSecret               string                 `json:"SharedSecret"`
	ProfileCurrency            string                 `json:"ProfileCurrency"`
	ProfileCountry             string                 `json:"ProfileCountry"`
	BaseEndPoint               string                 `json:"BaseEndPoint"`
	CreditCardInfo             *models.CreditCardInfo `json:"CreditCard"`
	ContentDownLoadURL         string                 `json:"ContentDownLoadURL"`
	PartnerPointOfSale         string                 `json:"PartnerPointOfSale"`
	BillingTerms               string                 `json:"BillingTerms"`
	PaymentTerms               string                 `json:"PaymentTerms"`
	Payments                   []*Payment             `json:"payments"`
	CountryCode                string                 `json:"CountryCode"`
	Currency                   string                 `json:"Currency"`
	ItineraryEndPoint          string                 `json:"ItineraryEndPoint"`
	PriceCheckTestHeader       string                 `json:"PriceCheckTestHeader"`
	BookingTestHeader          string                 `json:"BookingTestHeader"`
	Filter                     string                 `json:"Filter"`
}
type Payment struct {
	Type            string          `json:"type"`
	CardType        string          `json:"card_type"`
	PaymentNumber   string          `json:"number"`
	SecurityCode    string          `json:"security_code"`
	ExpirationMonth string          `json:"expiration_month"`
	ExpirationYear  string          `json:"expiration_year"`
	BillingContact  *BillingContact `json:"billing_contact"`
}
type BillingContact struct {
	GivenName  string   `json:"given_name"`
	FamilyName string   `json:"family_name"`
	Email      string   `json:"email"`
	Phone      *Phone   `json:"phone"`
	Address    *Address `json:"address"`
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
