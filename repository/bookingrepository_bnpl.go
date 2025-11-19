package repository

import "roomres/utils"

func (m *BookingRepository) UpdatePayByDate(bookingId int, payByDate utils.NullTime) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec("update bookings set pay_by_date = ? where id = ?", payByDate, bookingId)

	return err.Error
}
