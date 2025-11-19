package model

type StripSetting struct {
	PublicKey string
	SecretKey string
}

type StripeTransactions struct {
	Transactions []*StripeTransactionSimple `json:"data"`
	HasMore      bool                       `json:"has_more"`
}

type StripeTransactionSimple struct {
	TransactionId string `json:"id"`
	PaymentRef    string `json:"source"`
}

type StripeTransaction struct {
	TransactionId string         `json:"id"`
	Amount        float32        `json:"amount"`
	AvailableOn   int64          `json:"available_on"`
	Created       int64          `json:"created"`
	Currency      string         `json:"currency"`
	Description   string         `json:"description"`
	ExchangeRate  float32        `json:"exchange_rate"`
	Fee           float32        `json:"fee"`
	Net           float32        `json:"net"`
	Status        string         `json:"status"`
	Type          string         `json:"type"`
	Source        *PaymentSource `json:"source"`
}

type PaymentSource struct {
	PaymentRef           string       `json:"id"`
	Object               string       `json:"object"`
	Amount               float32      `json:"amount"`
	AmountRefunded       float32      `json:"amount_refunded"`
	Created              int64        `json:"created"`
	Currency             string       `json:"currency"`
	Customer             string       `json:"customer"`
	Description          string       `json:"description"`
	Destination          string       `json:"destination"`
	FailureCode          string       `json:"failure_code"`
	FailureMessage       string       `json:"failure_message"`
	Livemode             bool         `json:"livemode"`
	Metadata             *PaymentMeta `json:"metadata"`
	Paid                 bool         `json:"paid"`
	PaymentMethod        string       `json:"payment_method"`
	PaymentMethodDetails interface{}  `json:"payment_method_details"`
	ReceiptEmail         string       `json:"receipt_email"`
	ReceiptNumber        string       `json:"receipt_number"`
	ReceiptUrl           string       `json:"receipt_url"`
	Refunded             bool         `json:"refunded"`
	Source               interface{}  `json:"source"`
	StatementDescriptor  string       `json:"statement_descriptor"`
	Status               string       `json:"status"`
}

type PaymentMeta struct {
	BookingId string `json:"bookingId"`
}
