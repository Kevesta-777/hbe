package model

import (
	"time"
)

type PayableInvoiceGroup struct {
	Id           int       `json:"id"`
	AgencyId     int       `json:"agencyId" gorm:"column:agency_id"`
	PoaDateId    int       `json:"poaDateId" gorm:"column:poa_date_id"`
	AgencyName   string    `json:"agencyName" gorm:"column:agencyName"`
	PoaDateValue time.Time `json:"poaDateValue" gorm:"column:poa_date_value"`
	TotalAmount  float32   `json:"total_amount" gorm:"column:total_amount"`
	PaidAt       string    `json:"paid_at"`
	CreatedAt    time.Time `json:"created_at"`
	ReportAt     time.Time `json:"report_at"`
}

type BasicData struct {
	Company       string
	AddressLine1  string
	AddressLine2  string
	Country       string
	BankName      string
	AccountName   string
	BankAddress   string
	Bsb           string
	AccountNumber string
	AgencyName    string
	Abn           string
	Currency      string
	Swift         string
}

type PoaInvoicePage struct {
	Total    int64                  `json:"total"`
	Offset   int64                  `json:"offset"`
	PageSize int64                  `json:"pageSize"`
	PoaList  []*PayableInvoiceGroup `json:"poaList"`
}

type PoaInvoiceFilterRequest struct {
	StartDate  time.Time `json:"startDate"`
	EndDate    time.Time `json:"endDate"`
	SearchType int       `json:"searchType"`
	PageSize   int       `json:"pageSize"`
	Page       int       `json:"page"`
	Offset     int       `json:"offset"`
	Paid       bool      `json:"paid"`
	AgencyId   int       `json:"agencyId"`
	PoaDateId  int       `json:"poaDateId"`
}

type PoaConfirmRequest struct {
	PoaGroupId int `json:"poaId"`
}

type AgencySendPdfInvoice struct {
	Id                    int    `json:"id"`
	PayableInvoiceGroupId int    `json:"payableInvoiceGroupId"`
	ContactName           string `json:"contactName"`
	ContactEmail          string `json:"contactEmail"`
	AgencyName            string `json:"agencyName"`
	ReportAt              string `json:"reportAt"`
}

type PoaSenderSetting struct {
	SenderName  string `json:"senderName"`
	SenderEmail string `json:"senderEmail"`
	CcEmails    string `json:"ccEmails"`
}
