package repository

const (
	GET_MANUAL_CONFIRMED_BOOKINGS = `
		SELECT b.*
		FROM bookings b
			left outer join loyalty_earning le on b.id = le.object_id and le.status in (1,2)
		WHERE  le.id is null and b.status IN (5, 109)
		AND b.check_in > now()
		`
)

func (m *LoyaltyEarningRepository) GetManualConfirmedBookingList() []*Booking {

	ormDb := m.GetConnection()

	var Bookings []*Booking
	ormDb.Raw(GET_MANUAL_CONFIRMED_BOOKINGS).Find(&Bookings)
	return Bookings
}
