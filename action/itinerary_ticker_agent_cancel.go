package action

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"
)

func (m *ItineraryTickerAction) ProcessAgentCancellationRequests() {

	//itineraries := m.BookingItineraryRepository.ListByStatus([]int{repository.ItineraryStatusHold, repository.ItineraryStatusDeferred, repository.ItineraryStatusExpired})
	itineraries := m.BookingItineraryRepository.ListByStatusAndBookingStatus(
		[]int{repository.ItineraryStatusHold, repository.ItineraryStatusDeferred, repository.ItineraryStatusExpired, repository.ItineraryStatusConfirmed},
		[]int{repository.BookingStatusItineraryReadyToAutoCancel})

	counter := 0

	fmt.Printf("repository.ItineraryStatusHold, repository.ItineraryStatusDeferred, repository.ItineraryStatusExpired itineraries = %d\n", len(itineraries))
	for _, itinerary := range itineraries {

		//fmt.Printf("0 itinerary %v \n", itinerary)

		bookings := m.BookingRepository.ListAllProductsByItineraryId(itinerary.Id, []int{repository.BookingStatusItineraryReadyToAutoCancel})

		if len(bookings) == 0 {
			//fmt.Printf("Not found hold booking, will update as expired status = %d\n", itinerary.Id)
			//itinerary.Status = repository.ItineraryStatusExpired
			//m.BookingItineraryRepository.Save(itinerary)

			continue
		}

		fmt.Printf("ProcessAgentCancellationRequests itinerary %d \n", itinerary.Id)

		if counter >= 10 {
			break
		}

		counter++

		failedCount := 0

		for _, booking := range bookings {

			if !((itinerary.Status == repository.ItineraryStatusConfirmed || itinerary.Status == repository.ItineraryStatusDeferred || itinerary.Status == repository.ItineraryStatusHold || itinerary.Status == repository.ItineraryStatusExpired) &&
				booking.Status == repository.BookingStatusItineraryReadyToAutoCancel) {
				continue
			}

			fmt.Printf("to be cancelled booking %d / itinerary id %d  \n", booking.BookingId, booking.ItineraryId)

			if booking.ProductTypeId == repository.ProductTypeIdHotel {
				// request cancellation
				bookingCancelRequest := &models.BookingCancelRequest{}
				bookingCancelRequest.AgencyId = booking.AgencyId
				bookingCancelRequest.ProviderId = booking.ProviderId
				bookingCancelRequest.Email = "bookings@room-res.com"

				bookingCancelRequest.Ref = booking.ProviderBookingRef
				bookingCancelRequest.InternalRef = fmt.Sprintf("%d", booking.BookingId)

				bookingCancelRequest.RoomConfirmationRefs = []string{}
				for _, room := range booking.BookingDetails.Rooms {
					bookingCancelRequest.RoomConfirmationRefs = append(bookingCancelRequest.RoomConfirmationRefs, fmt.Sprintf("%d", room.ConfirmationRef))
				}

				var bookingCancelResponse *models.BookingCancelResponse = m.HbeClient.CancelBooking(bookingCancelRequest)

				if bookingCancelResponse == nil || bookingCancelResponse.Status != "200" {
					// send failed cancellation email
					// skip
					//cxlError = true
					failedCount++
					fmt.Printf("failed hotel booking cancel %d \n", booking.BookingId)

					booking.Status = repository.BookingStatusAgentRequestCancellation
					m.BookingRepository.Save(booking)

					continue
				}

				for i, roomCancellationRef := range bookingCancelResponse.RoomCancelRefs {
					booking.BookingDetails.Rooms[i].CancellationRef = roomCancellationRef
				}

				booking.CancelRef = bookingCancelResponse.CancelRef

				m.BookingRepository.Save(booking)

				if booking.ProviderId == models.DirectSupplier && itinerary.RequestedPaymentMethod != "" {
					//send cancellation email for DS
					m.EmailAction.SendCancellationEmailToArrivia(booking.BookingId)
				}

				if models.IsConfirmationCancellationRequired(booking.ProviderId) {

					time.Sleep(time.Duration(10) * time.Second)

					// confirmed requested cancelltion
					bookingCancelConfirmationRequest := &models.BookingCancelConfirmationRequest{}
					bookingCancelConfirmationRequest.AgencyId = booking.AgencyId
					bookingCancelConfirmationRequest.ProviderId = booking.ProviderId
					bookingCancelConfirmationRequest.Ref = booking.ProviderBookingRef
					bookingCancelConfirmationRequest.InternalRef = fmt.Sprintf("%d", booking.BookingId)

					if bookingCancelResponse.Refund != nil {
						bookingCancelConfirmationRequest.Refund = bookingCancelResponse.Refund
					}

					bookingCancelConfirmationRequest.RoomConfirmationRefs = []string{}
					for _, room := range booking.BookingDetails.Rooms {
						bookingCancelConfirmationRequest.RoomConfirmationRefs = append(bookingCancelConfirmationRequest.RoomConfirmationRefs, fmt.Sprintf("%d", room.ConfirmationRef))
					}

					if bookingCancelResponse != nil {
						bookingCancelConfirmationRequest.CancelRef = bookingCancelResponse.CancelRef
					}

					var bookingCancelConfirmResponse *models.BookingCancelConfirmationResponse = m.HbeClient.CancelBookingConfirm(bookingCancelConfirmationRequest)

					if bookingCancelConfirmResponse == nil || bookingCancelConfirmResponse.Status != "200" {
						failedCount++
						fmt.Printf("failed hotel booking cancel in confirm %d \n", booking.BookingId)

						booking.Status = repository.BookingStatusAgentRequestCancellation
						m.BookingRepository.Save(booking)

						continue
					}

					for i, roomCancellationRef := range bookingCancelConfirmResponse.RoomCancelRefs {
						booking.BookingDetails.Rooms[i].CancellationRef = roomCancellationRef
					}

					m.BookingRepository.Save(booking)
				}

				booking.Status = repository.BookingStatusItineraryHoldCancel
				booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}
				m.BookingRepository.Save(booking)
			} else if booking.ProductTypeId == repository.ProductTypeIdTransfer {
				fmt.Printf("Transfer = %s\n", booking.ProviderBookingRef)
				transferBooking := m.TransferBookingRepository.GetByBookingReference(booking.ProviderBookingRef)
				if transferBooking == nil {

					booking.Status = repository.BookingStatusAgentRequestCancellation
					m.BookingRepository.Save(booking)

					continue
				}

				bookingResponse, error := m.HolidayTaxClient.CancelBooking(booking.ProviderBookingRef, "")
				if error != nil {
					failedCount++
					fmt.Printf("failed transfer booking cancel %d \n", booking.BookingId)

					transferBooking.Status = repository.BookingStatusAgentRequestCancellation
					m.TransferBookingRepository.Save(transferBooking)

					booking.Status = repository.BookingStatusAgentRequestCancellation
					m.BookingRepository.Save(booking)

					continue
				}

				if bookingResponse.Error != nil {
					errorStr, _ := json.Marshal(bookingResponse.Error)
					if !strings.Contains(string(errorStr), "This booking is already cancelled.") {
						failedCount++
						fmt.Printf("failed transfer booking cancel %d \n", booking.BookingId)

					}

					transferBooking.Status = repository.BookingStatusAgentRequestCancellation
					m.TransferBookingRepository.Save(transferBooking)

					booking.Status = repository.BookingStatusAgentRequestCancellation
					m.BookingRepository.Save(booking)

					continue
				}

				//update record
				transferBooking.Status = repository.BookingStatusItineraryHoldCancel
				cancelledAt := time.Now().UTC()
				transferBooking.CancelledAt = cancelledAt

				m.TransferBookingRepository.Save(transferBooking)

				booking.Status = repository.BookingStatusItineraryHoldCancel
				booking.CancelledAt = utils.NullTime{Time: cancelledAt, Valid: true}

				m.BookingRepository.Save(booking)

			} else if booking.ProductTypeId == repository.ProductTypeIdAttraction {

				cancelResponse := m.AttractionAction.CancelAttraction(booking)

				if cancelResponse.Success == 1 {

					fmt.Printf("attraction booking cancelled %d \n", booking.BookingId)

					booking.Status = repository.BookingStatusItineraryHoldCancel
					booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}

					m.BookingRepository.Save(booking)
				} else {

					fmt.Printf("failed attraction booking cancel %d \n", booking.BookingId)

					booking.Status = repository.BookingStatusAgentRequestCancellation
					m.BookingRepository.Save(booking)
				}
			} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {

				cancelResponse := m.ItineraryAction.CarRentalAction.CancelCarRental(booking)

				if cancelResponse.Success == 1 {

					fmt.Printf("attraction booking cancelled %d \n", booking.BookingId)

					booking.Status = repository.BookingStatusItineraryHoldCancel
					booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}

					m.BookingRepository.Save(booking)
				} else {

					fmt.Printf("failed attraction booking cancel %d \n", booking.BookingId)

					booking.Status = repository.BookingStatusAgentRequestCancellation
					m.BookingRepository.Save(booking)
				}
			} else if booking.ProductTypeId == repository.ProductTypeIdMultiTour {

				cancelResponse := m.ItineraryAction.MultiTourAction.CancelMultiTour(booking)

				if cancelResponse.Success == 1 {

					fmt.Printf("attraction booking cancelled %d \n", booking.BookingId)

					booking.Status = repository.BookingStatusItineraryHoldCancel
					booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}

					m.BookingRepository.Save(booking)
				} else {

					fmt.Printf("failed attraction booking cancel %d \n", booking.BookingId)

					booking.Status = repository.BookingStatusAgentRequestCancellation
					m.BookingRepository.Save(booking)
				}
			}
		}
	}
}
