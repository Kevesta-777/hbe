package action

import (
	"encoding/json"
	"fmt"
	"roomres/bokun"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryCloneAction) UpdateItineraryMultiTours(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest) bool {

	if request.MultiTours != nil {

		multitourSettingVariable := m.ProfileRepository.GetVariable(m.Context.Profile.Id, repository.MultitourSettingEnum)
		mainContactDetails := []*bokun.AnswerDto{}
		if multitourSettingVariable != nil && multitourSettingVariable.Value != "" {
			var multitourSettings *model.MultiTourSettings
			err := json.Unmarshal([]byte(multitourSettingVariable.Value), &multitourSettings)
			if err != nil {
				fmt.Println("error", err)
				return false
			}

			if multitourSettings != nil && multitourSettings.DefaultSettings != nil {
				mainContactDetails = m.ItineraryAction.GetMultiTourMainContactDetails(multitourSettings)
			}
		}

		for _, booking := range itinerary.MultiTourBookings {

			oldId := booking.BookingId
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.MultiTours {
				if temp.Id == oldId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil ||
				bookingContact.MultiTourToClone == nil ||
				bookingContact.MultiTourToClone.BookingAnswers == nil {
				return false
			}

			activityBookings := bookingContact.MultiTourToClone.BookingAnswers.ActivityBookings
			passenger := activityBookings[0].Passengers[0]
			//get first name and last name
			firstName := ""
			lastName := ""
			for _, item := range passenger.PassengerDetails {
				if item.QuestionId == "firstName" {
					firstName = item.Values[0]
				} else if item.QuestionId == "lastName" {
					lastName = item.Values[0]
				}
			}

			booking.BookingGroupCode = itinerary.Code
			booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)
			booking.Email = m.Context.Agency.Email
			booking.Status = 100
			booking.ProviderBookingRef = ""

			booking.PaidAt = utils.NullTime{Valid: false}
			booking.PaymentRef = ""

			activityDb, err := model.NewMultiTourBookingDbFromBooking(booking)

			if err != nil {
				return false
			}
			activityDb.Details.BookingRequest.ItineraryId = itinerary.Id

			//create cart session
			// sessionId := fmt.Sprintf("RC%d", time.Now().UnixNano())
			// activityDb.Details.BookingRequest.CheckoutRequest.ShoppingCart.Uuid = sessionId
			// for _, activityBooking := range activityDb.Details.BookingDetail.ActivityBookings {
			// 	err, _ := m.BokunApiClient.CartAddActivity(&bokun.CartAddActivityRequest{
			// 		SessionId: sessionId,
			// 		Body: &bokun.ActivityBookingRequest{
			// 			ActivityId:         activityBooking.Id,
			// 			RateId:             activityBooking.Activity.DefaultRateId,
			// 			StartTimeId:        activityBooking.StartTimeId,
			// 			Date:               activityBooking.StartTime,
			// 			Pickup:             activityBooking.Pickup,
			// 			PickupPlaceId:      activityBooking.PickupPlace.Id,
			// 			PickupDescription:  activityBooking.PickupPlaceDescription,
			// 			Dropoff:            activityBooking.Dropoff,
			// 			DropoffPlaceId:     activityBooking.DropoffPlace.Id,
			// 			DropoffDescription: activityBooking.DropoffPlaceDescription,
			// 		}})

			// 	if err != nil {
			// 		return false
			// 	}
			// }

			activityDb.Details.BookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers.MainContactDetails = mainContactDetails

			paxIndex := 0
			for _, activityBooking := range bookingContact.MultiTourToClone.BookingAnswers.ActivityBookings {
				for _, passenger := range activityBooking.Passengers {
					firstName := ""
					lastName := ""
					for _, item := range passenger.PassengerDetails {
						if item.QuestionId == "firstName" {
							firstName = item.Values[0]
						} else if item.QuestionId == "lastName" {
							lastName = item.Values[0]
						}
					}
					activityDb.Details.BookingRequest.Paxes[paxIndex].Firstname = firstName
					activityDb.Details.BookingRequest.Paxes[paxIndex].Lastname = lastName
					paxIndex++
				}
			}

			activityDb.Details.BookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers.ActivityBookings = activityBookings

			activityDb.Details.ConfirmationRequest = nil
			activityDb.Details.CancellationResponse = nil

			activityDb.UpdateMultiTourDetailsBookingData()

			//create multitour booking
			m.BookingRepository.Save(booking)
		}

	}

	return true
}
