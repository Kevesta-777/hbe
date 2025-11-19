package repository

import "time"

func (m *RefundRepository) ListRefundsForInvoice(agencyId int, paymentType string, completedBy time.Time) []*PureRefund {

	ormDb := m.GetConnection()

	var items []*PureRefund

	ormDb.Raw(
		`
			select r.*
			from refunds r
				join bookings b on r.booking_id = b.id
				left outer join payable_invoice pi on r.booking_id = pi.booking_id and pi.amount < 0
				left outer join payable_invoice pi_pos on r.booking_id = pi.booking_id and pi.amount >= 0
			where b.agency_id = ? and r.status in (1) and r.amount != 0.0 and pi.id is null and r.payment_type = ? and r.completed_at < ?
				and not (b.status in (5, 14) and pi_pos.id is null and r.partial)
			`, agencyId, paymentType, completedBy).Find(&items)

	return items
}
