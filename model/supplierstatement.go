package model

import "time"

type SupplierStatement struct {
	Id                 int       `json:"id"`
	ProviderId         int       `json:"providerId"`
	StatementRef       string    `json:"statementRef"`
	AmountPaid         float32   `json:"amountPaid"`
	StatementDate      time.Time `json:"statementDate"`
	RegisteredByUserId int       `json:"registeredByUserId"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`

	Firstname    string  `json:"firstname"`
	Lastname     string  `json:"lastname"`
	Providername string  `json:"providername"`
	TotalPrice   float32 `json:"totalPrice"`
}

type SupplierStatementPage struct {
	Total                 int                  `json:"total"`
	Offset                int                  `json:"offset"`
	PageSize              int                  `json:"pageSize"`
	SupplierStatementList []*SupplierStatement `json:"supplierStatementList"`
}

type SupplierStatementSearch struct {
	Query      string `json:"query"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
	ProviderId int    `json:"providerId"`
}
