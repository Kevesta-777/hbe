package model

type AttractionDetails struct {
	BookingRequest         *AttractionBookingRequest `json:"bookingRequest"`
	ActivityDetail         *ActivityDetail           `json:"activityDetail"`
	ResponseData           *AttractionResponseData   `json:"responseData"`
	CancellationPolicyText string                    `json:"cancellationPolicyText"`
}

type AttractionBookingRequest struct {
	From         string               `json:"from"`
	To           string               `json:"to"`
	ActivityCode string               `json:"activityCode"`
	ModalityCode string               `json:"modalityCode"`
	Paxes        []*PaxRequest        `json:"paxes"`
	Email        string               `json:"email"`
	Phone        string               `json:"phone"`
	Answers      []*AnswerAndQuestion `json:"answers"`
}

type PaxRequest struct {
	Age       int    `json:"age"`
	Firstname string `json:"firstname,omitempty"`
	Lastname  string `json:"lastname,omitempty"`
	Type      string `json:"type,omitempty"`
}

type AnswerAndQuestion struct {
	Answer   string `json:"answer"`
	Question string `json:"question"`
	Code     string `json:"code"`
}

type ActivityDetail struct {
	Code            string           `json:"code"`
	Name            string           `json:"name"`
	ActivityCode    string           `json:"activityCode"`
	Type            string           `json:"type"`
	CountryCode     string           `json:"countryCode"`
	CountryName     string           `json:"countryName"`
	DestinationCode string           `json:"destinationCode"`
	DestinationName string           `json:"destinationName"`
	Currency        string           `json:"currency"`
	CurrencyName    string           `json:"currencyName"`
	ModalityCount   int              `json:"modalityCount"`
	Modalities      []*Modality      `json:"modalities"`
	Content         *ActivityContent `json:"content"`
	OperationDays   []string         `json:"operationDays"`
}

type Modality struct {
	Code                string          `json:"code"`
	Name                string          `json:"name"`
	DurationValue       float32         `json:"durationValue"`
	DurationMetric      string          `json:"durationMetric"`
	Comments            []string        `json:"comments"`
	SupplierInformation string          `json:"supplierInformation"`
	ProviderInformation string          `json:"providerInformation"`
	DestinationCode     string          `json:"destinationCode"`
	RateCode            string          `json:"rateCode"`
	Rates               []*ActivityRate `json:"rates"`
	Languages           []string        `json:"languages"`
	UniqueIdentifier    string          `json:"uniqueIdentifier"`
	AmountUnitType      string          `json:"amountUnitType"`
}

type ActivityRate struct {
	RateCode  string `json:"rateCode"`
	RateClass string `json:"rateClass"`
	Name      string `json:"name"`
}

type ActivityContent struct {
	Name                  string           `json:"name"`
	Images                []*ActivityImage `json:"images"`
	ActivityFactsheetType string           `json:"activityFactsheetType"`
	ActivityCode          string           `json:"activityCode"`
	ModalityCode          string           `json:"modalityCode"`
	ModalityName          string           `json:"modalityName"`
	ContentId             string           `json:"contentId"`
	Description           string           `json:"description"`
	Summary               string           `json:"summary"`
	Highlights            []string         `json:"highlights"`
}

type ActivityImage struct {
	Urls []*ActivityImageUrl `json:"urls"`
}

type ActivityImageUrl struct {
	Resource string `json:"resource"`
	SizeType string `json:"sizeType"`
}

type AttractionResponseData struct {
	IsConfirmResponse bool   `json:"isConfirmResponse"`
	CreationDate      string `json:"creationDate"`
	//CreationUser time.Time    `json:"creationUser"`
	PaymentData *PaymentData `json:"paymentData"`

	Reference string `json:"reference"`
	Status    string `json:"status"`

	Currency        string  `json:"currency"`
	PendingAmount   float32 `json:"pendingAmount"`
	ClientReference string  `json:"clientReference"`
	Total           float32 `json:"total"`
}

type PaymentData struct {
	PaymentType      string            `json:"paymentType"`
	InvoicingCompany *InvoicingCompany `json:"invoicingCompany"`
	Description      string            `json:"description"`
}

type InvoicingCompany struct {
	Code               string `json:"code"`
	Name               string `json:"name"`
	RegistrationNumber string `json:"registrationNumber"`
}
