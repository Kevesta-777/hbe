package repository

import (
	"fmt"
	"roomres/utils"
	"time"
)

const (
	QUERY_GET_BOOKING_FROM_ITINERARY = `
	SELECT b.*
	FROM bookings b
	JOIN itinerary i ON b.itinerary_id = i.id
	WHERE i.id = ?
	  AND b.status = 109
	  AND i.requested_payment_method = 'poa'
	  AND i.status = 6
	  AND i.pay_by_date BETWEEN '2024-02-19' AND ?
	  `
)

func (m *BookingRepository) GetBnplBookingList(currentDate string, itineraryId int) []*Booking {

	ormDb := m.GetConnection()

	var BookingList []*Booking

	SourceDate := utils.ConvertStringToTimeWithFormat(currentDate, utils.LayoutYYYYMMDDHHMMSS).AddDate(0, 0, 14)

	followingWeek := utils.GetFirstWeekdayBefore(SourceDate, time.Monday)

	ormDb.Raw(QUERY_GET_BOOKING_FROM_ITINERARY, itineraryId, followingWeek.Format("2006-01-02")).Find(&BookingList)

	for _, bookingItem := range BookingList {
		fmt.Println("bookingItem", bookingItem.BookingId, itineraryId, followingWeek.Format("2006-01-02"))
	}

	return BookingList

}
