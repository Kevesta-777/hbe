package model

import (
	"time"
)

type DashboardReport struct {
	Id             int                  `json:"id"`
	ReportTypeId   int                  `json:"report_type_id"`
	ReportDataJson string               `json:"-"`
	ReportData     *DashboardReportData `json:"report_data"`
	ReportName     string               `json:"report_name"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

type DashboardReportData struct {
	ReportTypeId int                      `json:"report_type_id"`
	Cols         []*DashboardReportColumn `json:"cols"`
	Rows         []*DashboardReportRow    `json:"rows"`
}

type DashboardReportColumn struct {
	DisplayName string `json:"display_name"`
}

type DashboardReportRow struct {
	Values []string `json:"values"`
}

type DashboardreportGetTypeRequest struct {
	ReportTypeId int `json:"report_type_id"`
}
