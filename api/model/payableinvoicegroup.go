package model
import (
	"time"
)


type PayableInvoiceGroup struct {
	Id                     int       `json:"id"`
	AgencyId               int       `json:"agencyId" gorm:"column:agency_id"`
	TotalAmount            float32   `json:"total_amount" gorm:"column:total_amount"`
	PaidAt             	   time.Time `json:"paid_at"`
	CreatedAt              time.Time `json:"created_at"`
	ReportAt               time.Time `json:"report_at"`
	AgencyName             string    `json:"agencyName" gorm:"column:agencyname"`
}



