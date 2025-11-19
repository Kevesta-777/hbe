package repository

import (
	"fmt"
	"roomres/utils"
	"time"
)

const (
	QUERY_GET_ITINERARY = `
    select i.*
	from itinerary i
	where i.requested_payment_method = 'poa' and i.status = 6 and
      i.pay_by_date between '2024-02-19' and ?`

	QUERY_UPDATE_BOOKINGS = `
	UPDATE bookings
		SET
			payment_type = 'poa',
			paid_at = ?,
			payment_ref = 'poa' || CAST(b.itinerary_id AS VARCHAR(50)),
			status = 5
		FROM bookings b
		JOIN itinerary i ON b.itinerary_id = i.id
		WHERE b.id = ?
		AND bookings.id = b.id
		AND b.status = 109
		AND i.requested_payment_method = 'poa'
		AND i.status = 6
		AND i.pay_by_date BETWEEN '2024-02-19' AND ?
    `

	QUERY_UPDATE_ITINERARY = `
	UPDATE itinerary
	SET
		paid_at = ?,
		payment_ref = 'poa' || CAST(id AS VARCHAR(50)),
		status = 1
	WHERE id = ?
	`
)

func (m *BookingItineraryRepository) GetBnplItineraryList(currentDate string) []*Itinerary {

	ormDb := m.GetConnection()

	var ItineraryList []*Itinerary

	SourceDate := utils.ConvertStringToTimeWithFormat(currentDate, utils.LayoutYYYYMMDDHHMMSS).AddDate(0, 0, 14)

	followingWeek := utils.GetFirstWeekdayBefore(SourceDate, time.Monday)

	ormDb.Raw(QUERY_GET_ITINERARY, followingWeek.Format(utils.LayoutYYYYMMDD)).Find(&ItineraryList)

	for _, itineraryListItem := range ItineraryList {
		fmt.Println("itineraryListItem", itineraryListItem.Code, followingWeek.Format(utils.LayoutYYYYMMDD))
	}

	return ItineraryList

}
func (m *BookingItineraryRepository) UpdateBnplBookingIsNotConfirmed(currentDate string, itineraryId int, BookingList []*Booking) error {

	ormDb := m.GetConnection()

	tx := ormDb.Begin()

	SourceDate := utils.ConvertStringToTimeWithFormat(currentDate, utils.LayoutYYYYMMDDHHMMSS).AddDate(0, 0, 14)

	followingWeek := utils.GetFirstWeekdayBefore(SourceDate, time.Monday)

	for _, bookingItem := range BookingList {

		fmt.Println("UpdateBnplBookingIsNotConfirmed bookingItem", bookingItem.BookingId, currentDate, bookingItem.BookingId, followingWeek.Format("2006-01-02"))

		if err := tx.Exec(QUERY_UPDATE_BOOKINGS, currentDate, bookingItem.BookingId, followingWeek.Format("2006-01-02")).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	fmt.Println("UpdateBnplBookingIsNotConfirmed Itinerary ", itineraryId, currentDate, itineraryId, followingWeek.Format("2006-01-02"))

	if err := tx.Exec(QUERY_UPDATE_ITINERARY, currentDate, itineraryId).Error; err != nil {
		tx.Rollback()
		return err
	}

	tx.Commit()

	fmt.Printf("Updated Successfullly!!\n")

	return nil
}
