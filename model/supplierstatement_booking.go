package model

import "time"

type SupplierStatementBooking struct {
	Id                  int       `json:"id"`
	SupplierStatementId int       `json:"supplierStatementId"`
	AmountPaid          float32   `json:"amountPaid"`
	BookingDate         time.Time `json:"bookingDate"`
	BookingId           int       `json:"bookingId"`
	SupplierRef         string    `json:"supplierRef"`
	RegisteredByUserId  int       `json:"registeredByUserId"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`

	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

type SupplierStatementBookingPage struct {
	Total                        int                         `json:"total"`
	Offset                       int                         `json:"offset"`
	PageSize                     int                         `json:"pageSize"`
	SupplierStatementBookingList []*SupplierStatementBooking `json:"supplierStatementBookingList"`
}

type SupplierStatementBookingSearch struct {
	SupplierStatementId int    `json:"supplierstatement_id"`
	Query               string `json:"query"`
	Limit               int    `json:"limit"`
	Offset              int    `json:"offset"`
}

type SupplierStatementBookingFlat struct {
	Id                  int       `json:"id"`
	SupplierStatementId int       `json:"supplierStatementId"`
	AmountPaid          float32   `json:"amountPaid"`
	BookingDate         time.Time `json:"bookingDate"`
	BookingId           int       `json:"bookingId"`
	SupplierRef         string    `json:"supplierRef"`
	RegisteredByUserId  int       `json:"registeredByUserId"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`

	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`

	ProviderName         string `json:"providerName"`
	SupplierStatementRef string `json:"supplierStatementRef"`
}
