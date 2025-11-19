package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"

	"github.com/go-errors/errors"
)

func (m *ItineraryAction) GetBookingInfos(bookingIds []int) []*model.BookingInfo {
	bookings := m.BookingRepository.GetBookings(bookingIds)

	bookingsToUse := []*repository.Booking{}

	for _, booking := range bookings {

		if booking.ProviderId == 1 || booking.ProviderId == 5 {
			booking.ProviderId = 18
		}

		if booking.ProviderId == 2 {
			continue
		}

		bookingsToUse = append(bookingsToUse, booking)
	}

	var results []*model.BookingInfo
	results = m.SendBookingInfoRequests(bookingsToUse)
	return results
}

func (m *ItineraryAction) SendBookingInfoRequests(bookings []*repository.Booking) []*model.BookingInfo {

	closableChannel := utils.NewClosableChannel()

	var responses []*model.BookingInfo

	var i int = 0
	var maxBatches int = 3

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}
	for i < maxBatches {
		go m.SendBookingInfoChannel(closableChannel, bookings[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 60

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*model.BookingInfo))
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(bookings) {
			go m.SendBookingInfoChannel(closableChannel, bookings[i])
			i++
		}
	}

	return responses
}
func (m *ItineraryAction) SendBookingInfoChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking) {

	defer func() {
		if err := recover(); err != nil {
			m.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("SendBookingInfoChannel[%d]", booking.ProviderId),
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.BookingInfo{
					BookingId:       booking.BookingId,
					RRBooking:       booking,
					SupplierBooking: nil,
				}
			})
		}
	}()

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- &model.BookingInfo{
			BookingId:       booking.BookingId,
			RRBooking:       booking,
			SupplierBooking: m.GetBookingInfo(booking),
		}
	})
}
