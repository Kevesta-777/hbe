package model

type DuplicateReport struct {
	Booking
	OrderId int `json:"orderId" gorm:"column:order_id"`
}

type DuplicateReportPage struct {
	Total               int                `json:"total"`
	Offset              int                `json:"offset"`
	PageSize            int                `json:"pageSize"`
	DuplicateReportList []*DuplicateReport `json:"duplicateReportList"`
}

type DuplicateReportSearch struct {
	QueryList *DuplicateReportRequest `json:"queryList"`
	Limit     int                     `json:"limit"`
	Offset    int                     `json:"offset"`
	Field     string                  `json:"field"`
}

type DuplicateReportRequest struct {
	AgencyId int    `json:"agencyId"`
	RoomType string `json:"roomType"`
	Status   int    `json:"status"`
}

type SingleCounter struct {
	Counter int `gorm:"column:counter"`
}

type ExcelReport struct {
	Content string `json:"content"`
}
