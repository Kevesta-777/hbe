package repository

func (m *BookingRepository) ListBookingWithNoSupplierInfoByRefundStatuses(refundStatuses []int) []*BookingReportShort {

	ormDb := m.GetConnection()

	var bookings []*BookingReportShort

	ormDb.Raw(`
    select
      b.id,
      b.booking_group_code,
      b.created_at
    from bookings b
	join refunds r on b.id = r.booking_id
	left outer join bookingsupplierinfo bsi on b.id = bsi.booking_id
    where r.status in (?)
    `, refundStatuses).Find(&bookings)

	return bookings
}
