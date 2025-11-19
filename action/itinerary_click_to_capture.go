package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"

	"github.com/go-errors/errors"
	// . "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) ClickToCapture(itineraryId int, bookingId int) *model.ItineraryClickToCaptureReponse {

	// itinerary := m.LoadItineraryByStatus(itineraryId, []int{
	// 	repository.BookingStatusNew,
	// 	repository.BookingStatusItineraryDraft,
	// 	repository.BookingStatusItineraryCustomerSubmitedSelection,
	// })

	booking := m.BookingRepository.Get(bookingId)
	// itinerary := m.BookingItineraryRepository.Get(itineraryId)

	//capture payment
	if booking.PaymentType == "poa" {
		if booking.PaidAt.Valid && booking.PaymentRef != "" {
			return &model.ItineraryClickToCaptureReponse{
				Success: false,
				Message: "POA Payment has been already taken",
			}
		} else {
			booking.PaymentRef = fmt.Sprintf("poa%d", itineraryId)
		}
	} else {
		_, err, _ := m.PaymentAction.CaptureUsingProfile(booking.ProfileId, booking.PaymentRef)
		if err != nil {
			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("Stripe Confirm Charge Error Itinerary %d", itineraryId),
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			var stripError struct {
				Message string `json:"message"`
			}

			err2 := json.Unmarshal([]byte(err.Error()), &stripError)

			if err2 != nil {
				message := fmt.Sprintf("Unable to Click-ToCapture : %s", err.Error())

				return &model.ItineraryClickToCaptureReponse{
					Success: false,
					Message: message,
				}
			} else {
				message := fmt.Sprintf("Unable to Click-ToCapture : %s", stripError.Message)

				return &model.ItineraryClickToCaptureReponse{
					Success: false,
					Message: message,
				}
			}
		}
	}
	booking.PaidAt.Time = time.Now()
	booking.PaidAt.Valid = true
	booking.Status = repository.BookingStatusConfirmed
	booking.PaymentStatus = repository.PaymentStatusSuccessed

	m.BookingRepository.Save(booking)

	return &model.ItineraryClickToCaptureReponse{
		Success: true,
		Message: fmt.Sprintf("Itinerary %d Payment has been successfully captured.", itineraryId),
	}
}
