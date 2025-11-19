package action

import (
	"database/sql"
	"fmt"
	"roomres/repository"
	"time"
)

func (m *ItineraryAction) UpdateBookingInfo(refundStatuses []int) {

	// bookings with refund request & no supplier info
	bookings := m.BookingRepository.ListBookingWithNoSupplierInfoByRefundStatuses(refundStatuses)

	m.UpdateBookingInfoByListOfBookings(bookings)
}

func (m *ItineraryAction) UpdateBookingInfoByBookingId(bookingId int) {

	m.UpdateBookingInfoByListOfBookings([]*repository.BookingReportShort{{Id:bookingId}})
}


func (m *ItineraryAction) UpdateBookingInfoByListOfBookings(bookings []*repository.BookingReportShort) {

	for _, booking := range bookings {

		fmt.Printf("booking:  %d \n", booking.Id)

		items := m.GetBookingInfos([]int{booking.Id})

		fmt.Printf("items returned:  %d \n", len(items))

		for _, item := range items {

			if item == nil {
				continue
			}

			//fmt.Printf("item :  %v \n", *item)

			if item.SupplierBooking == nil {
				fmt.Printf("item FAILED \n")
				m.BookingSupplierInfoRepository.Delete(booking.Id)
				continue
			}

			if item.SupplierBooking.Status == "" {
				fmt.Printf("item EMPTY \n")
				m.BookingSupplierInfoRepository.Delete(booking.Id)
				continue
			}

			bookingInfo := &repository.BookingSupplierInfo{
				BookingId:      item.BookingId,
				SupplierTotal:  sql.NullFloat64{Valid: true, Float64: float64(item.SupplierBooking.TotalAmount)},
				SupplierStatus: sql.NullString{Valid: true, String: item.SupplierBooking.Status},
				UpdatedAt:      time.Now().UTC(),
			}

			var currentBookingInfo = m.BookingSupplierInfoRepository.Get(bookingInfo.BookingId)

			if currentBookingInfo == nil {
				m.BookingSupplierInfoRepository.Create(bookingInfo)
			} else {
				m.BookingSupplierInfoRepository.Update(bookingInfo)
			}


			//time.Sleep(time.Millisecond * 200)
		}
	}
}