package model

import "roomres/repository"

var (
	report_dashboard_statuses string = `
select
	r.profile_id,
	r.product_type_id,
	r.report_year,
	r.report_month,
	r.confirmed as "Confirmed",
	r.cancelled_with_charges as "Cancelled with Charges",
	r.agent_cancelled as "Agent Cancelled",
	r.cancelled as "Cancelled",
	r.refund_request_queue as "Refund Request Queue",
	r.refund_approval_full as "Refund Approval Queue – Fully Ref",
	r.refund_approval_manual_zero as "Refund Approval Queue - Manual $0 Refund",
	r.refund_approval_manual_nonzero as "Refund Approval Queue – Manual >$0",
	r.refund_completed as "Completed Refund – Fully Refundable"	
from
(` + repository.DashboardStatusesReportSql +
		`
) r
`
)

var (
	DashboardStatusesReportHeaders = []string{
		"Confirmed",
		"Cancelled with Charges",
		"Agent Cancelled",
		"Cancelled",
		"Refund Request Queue",
		"Refund Approval Queue – Fully Ref",
		"Refund Approval Queue - Manual $0 Refund",
		"Refund Approval Queue – Manual >$0",
		"Completed Refund – Fully Refundable",
	}
)

type DashboardStatusesReportRequest struct {

	ProfileId int `json:"profileId"`
}

type DashboardStatusesReport struct {
	Headers []string                       `json:"headers"`
	Items   []*DashboardStatusesReportItem `json:"items"`
}

type DashboardStatusesReportItem struct {
	ProductTypeId   int    `json:"productTypeId"`
	ProductTypeName string `json:"productTypeName"`
	DateLabel       string `json:"dateLabel"`

	Cols []string `json:"cols"`
}
