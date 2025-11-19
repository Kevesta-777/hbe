package repository

var (
	DashboardStatusesReportSql string = `
	select
		b.profile_id,
		b.product_type_id,
		extract(year from b.check_in) as report_year,  
		extract(month from b.check_in) as report_month, 
		sum(case when b.status = 5 then 1 else 0 end) as confirmed,
		sum(case when b.status = 14 then 1 else 0 end) as cancelled_with_charges,
		sum(case when b.status = 12 then 1 else 0 end) as agent_cancelled,
		sum(case when b.status = 10 then 1 else 0 end) as cancelled,
		sum(case when r.booking_id is null then 0 else r.refund_request_queue end) as refund_request_queue,
		sum(case when r.booking_id is null then 0 else r.refund_approval_full end) as refund_approval_full,
		sum(case when r.booking_id is null then 0 else r.refund_approval_manual_zero end) as refund_approval_manual_zero,
		sum(case when r.booking_id is null then 0 else r.refund_approval_manual_nonzero end) as refund_approval_manual_nonzero,
		sum(case when r.booking_id is null then 0 else r.refund_completed end) as refund_completed
	from bookings b
		left outer join
		(
			select 
				r.booking_id,
				sum(case when r.status = -1 then 1 else 0 end) as refund_request_queue,
				sum(case when r.status = 0 and r.type = 0 then 1 else 0 end) as refund_approval_full,
				sum(case when r.status = 0 and r.type = 1 and r.amount = 0.0 then 1 else 0 end) as refund_approval_manual_zero,
				sum(case when r.status = 0 and r.type = 1 and r.amount > 0.0 then 1 else 0 end) as refund_approval_manual_nonzero,
				sum(case when r.status = 1 then 1 else 0 end) as refund_completed
			from refunds r
				join bookings b on r.booking_id = b.id
			where b.check_in between '2020-01-01' and '2021-12-31'
			group by r.booking_id	
		) as r on b.id = r.booking_id
	where b.check_in between '2020-01-01' and '2021-12-31' and b.product_type_id > 0
	group by b.profile_id, b.product_type_id, report_year, report_month
	order by b.profile_id, b.product_type_id, report_year, report_month
`

	DashboardStatusesReportProfileTotalSql string = `
	select
		b.product_type_id,
		b.report_year,  
		b.report_month, 
		sum(b.confirmed) as confirmed,
		sum(b.cancelled_with_charges) as cancelled_with_charges,
		sum(b.agent_cancelled) as agent_cancelled,
		sum(b.cancelled) as cancelled,
		sum(b.refund_request_queue) as refund_request_queue,
		sum(b.refund_approval_full) as refund_approval_full,
		sum(b.refund_approval_manual_zero) as refund_approval_manual_zero,
		sum(b.refund_approval_manual_nonzero) as refund_approval_manual_nonzero,
		sum(b.refund_completed) as refund_completed
	from (` + DashboardStatusesReportSql + `
) as b
where b.profile_id in (?)
group by b.product_type_id, b.report_year, b.report_month
order by b.product_type_id, b.report_year, b.report_month
`
)

type DashboardStatusesReportItem struct {
	ProductTypeId               int `gorm:"column:product_type_id"`
	Year                        int `gorm:"column:report_year"`
	Month                       int `gorm:"column:report_month"`
	Confirmed                   int `gorm:"column:confirmed"`
	CancelledWithCharges        int `gorm:"column:cancelled_with_charges"`
	AgentCancelled              int `gorm:"column:agent_cancelled"`
	Cancelled                   int `gorm:"column:cancelled"`
	RefundRequestQueue          int `gorm:"column:refund_request_queue"`
	RefundApprovalFull          int `gorm:"column:refund_approval_full"`
	RefundApprovalManualZero    int `gorm:"column:refund_approval_manual_zero"`
	RefundApprovalManualNonZero int `gorm:"column:refund_approval_manual_nonzero"`
	RefundCompleted             int `gorm:"column:refund_completed"`
}

func (m *BookingRepository) ListDashboardStatusesReportItems(profileIds []int) []*DashboardStatusesReportItem {

	ormDb := m.GetConnection()

	var items []*DashboardStatusesReportItem

	ormDb.Raw(DashboardStatusesReportProfileTotalSql, profileIds).Find(&items)

	return items
}
