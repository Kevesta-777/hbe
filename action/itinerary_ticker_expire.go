package action

import (
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *ItineraryTickerAction) ProcessItineraries() {

	itineraries := m.BookingItineraryRepository.ListByStatus([]int{repository.ItineraryStatusCreated, repository.ItineraryStatusExpired})

	for _, itinerary := range itineraries {

		bookings := m.BookingRepository.ListByItineraryId(itinerary.Id, []int{repository.BookingStatusItineraryDraft})

		if len(bookings) == 0 {

			continue
		}

		fmt.Printf("ProcessItineraries itinerary %d \n", itinerary.Id)

		currentDate := utils.GetLocalCompanyTime(time.Now().UTC())

		allBookingsExpired := true
		//itineraryTotal := float32(0.0)

		for _, booking := range bookings {

			if booking.Status == repository.BookingItineraryStatusNotAvailable {
				continue
			}

			if booking.CheckIn.AddDate(0, 0, 1).Before(currentDate) {

				if booking.Status != repository.BookingStatusItineraryDraftExpired {

					booking.Status = repository.BookingStatusItineraryDraftExpired
					m.BookingRepository.Save(booking)
				}
			}

			if booking.Status == repository.BookingStatusItineraryDraft {
				allBookingsExpired = false

				//itineraryTotal += booking.Total
			}
		}

		if allBookingsExpired {

			if itinerary.Status != repository.ItineraryStatusExpired /*|| itinerary.TotalChargeAmount != itineraryTotal*/ {

				itinerary.Status = repository.ItineraryStatusExpired
				//itinerary.TotalChargeAmount = itineraryTotal
				m.BookingItineraryRepository.Save(itinerary)
			}

		} else {

			if itinerary.Status != repository.ItineraryStatusCreated /*|| itinerary.TotalChargeAmount != itineraryTotal*/ {

				itinerary.Status = repository.ItineraryStatusCreated
				//itinerary.TotalChargeAmount = itineraryTotal
				m.BookingItineraryRepository.Save(itinerary)
			}
		}
	}

}
