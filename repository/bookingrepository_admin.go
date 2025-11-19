package repository

import (
	"fmt"
	"time"
)

/*
func(m *BookingRepository) UpdateBooking(bookingId int, status int, total, providerTotal, commissionPayable float32) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update bookings
		set
			status = ?,
			total = ?,
			provider_total = ?,
			commission_payable = ?
		where id = ?`,
		status, bookingId, total, providerTotal, commissionPayable)

	return err.Error
}
*/

type BookingUpdate struct {
	BookingId        int       `gorm:"primary_key;column:id"`
	AgencyId         int       `gorm:"column:agency_id"`
	UserId           int       `gorm:"column:user_id"`
	Status           int       `gorm:"column:status"`
	ProviderId       int       `gorm:"column:provider_id"`
	RoomType         string    `gorm:"column:room_type"`
	CustomerName     string    `gorm:"column:customer_name"`
	CheckIn          time.Time `gorm:"column:check_in"`
	CheckOut         time.Time `gorm:"column:check_out"`
	Total            float32   `gorm:"column:total"`
	ProviderTotal    float32   `gorm:"column:provider_total"`
	Commission       float32   `gorm:"column:commission" json:"-"`
	CommissionPayout float32   `gorm:"column:commission_payout" json:"commissionPayout"`
	CommissionRr     float32   `gorm:"column:commission_rr" json:"-"`
	BookingRef       string    `gorm:"column:booking_ref"`
	Hcn              string    `gorm:"column:hcn"`
	HotelId          int       `gorm:"column:hotel_id"`
	HotelPhoneNumber string    `gorm:"column:hotel_phone_number"`
	HotelName        string    `gorm:"-"`
	HotelAddress     string    `gorm:"-"`
	BoardType        string    `gorm:"-"`
}

func (m *BookingUpdate) TableName() string {
	return "bookings"
}

func (m *BookingRepository) UpdateBooking(bookingUpdate *BookingUpdate) error {

	ormDb := m.GetConnection()

	transDB := ormDb.Begin()

	err := transDB.Save(bookingUpdate)

	fmt.Printf("transfer booking update 2->> %v \n", *bookingUpdate)

	if err.Error == nil {

		var transferBooking TransferBooking

		fmt.Printf("transfer booking update 3->> %v \n", *bookingUpdate)

		if !transDB.Where("id=?", bookingUpdate.BookingId).First(&transferBooking).RecordNotFound() {

			transferBooking.AgencyId = bookingUpdate.AgencyId
			transferBooking.UserId = bookingUpdate.UserId
			transferBooking.Status = bookingUpdate.Status
			transferBooking.TotalPrice = bookingUpdate.Total
			transferBooking.ProviderTotal = bookingUpdate.ProviderTotal
			transferBooking.CommissionPayout = bookingUpdate.CommissionPayout
			transferBooking.CommissionCompany = bookingUpdate.CommissionRr

			err = transDB.Save(&transferBooking)

			if err.Error != nil {
				transDB.Rollback()
				return err.Error
			}
		}
	}

	transDB.Commit()

	return err.Error
}
