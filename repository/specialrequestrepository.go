package repository

func (m *BookingRepository) SaveSpecialRequest(bookingId int, specialrequest string) error {
	ormDb := m.GetConnection()
	res := ormDb.Model(&Booking{})
	err := res.Where("id = ?", bookingId).Update("special_request", specialrequest).Error

	return err
}
