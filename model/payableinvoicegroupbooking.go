package model

type PayableInvoiceGroupBooking struct {
	PayableInvoiceGroupID       int       `json:"payableInvoiceGroupId" gorm:"column:payable_invoice_group_id"`
	PayableInvoiceID        	int       `json:"payableInvoiceId" gorm:"column:payable_invoice_id"`
}
