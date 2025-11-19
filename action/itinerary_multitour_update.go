package action

import (
	"fmt"
	"roomres/bokun"
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) UpdateMultitourItinerary(request *model.MultitourUpdateRequest) bool {

	bookingId := request.BookingId
	guests := request.Paxes
	booking := m.BookingRepository.Get(bookingId)

	// passengers := request.Passengers
	// answers := request.Answers
	// pickupAnswers := request.PickupAnswers

	if booking.Status == repository.BookingStatusItineraryHold || booking.Status == repository.BookingStatusDepositTaken || booking.Status == repository.BookingStatusConfirmed || booking.Status == repository.BookingStatusDeferredConfirmed {
		updateRequest := []*bokun.ActivityBookingAnswersDto{}
		for _, item := range request.ActivityBookings {
			updateRequest = append(updateRequest, &bokun.ActivityBookingAnswersDto{
				Passengers:    item.Passengers,
				Answers:       item.Answers,
				PickupAnswers: item.PickupAnswers,
			})
		}
		//update bokun booking data
		err := m.MultiTourAction.BokunApiClient.UpdateBooking(booking.ProviderBookingRef, updateRequest)
		fmt.Println("UpdateBooking err", err)
		if err != nil {
			return false
		}
	}

	changedContents := []string{}

	firstName := guests[0].Firstname
	lastName := guests[0].Lastname

	if booking.CustomerName != fmt.Sprintf("%s %s", firstName, lastName) {
		changedContents = append(changedContents, fmt.Sprintf(
			"Customer Name was %s has been changed to %s.",
			booking.CustomerName,
			fmt.Sprintf("%s %s", firstName, lastName),
		))
	}

	activityDb, _ := model.NewMultiTourBookingDbFromBooking(booking)

	booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)
	bookingRequest := activityDb.Details.BookingRequest

	for idx, activityBooking := range bookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers.ActivityBookings {

		oldPassengers := activityBooking.Passengers
		passengers := request.ActivityBookings[idx].Passengers
		answers := request.ActivityBookings[idx].Answers
		pickupAnswers := request.ActivityBookings[idx].PickupAnswers

		var mappingPassengerInfo = func(passenger *bokun.PassengerAnswersDto) map[string]string {
			result := map[string]string{}
			for _, item := range passenger.PassengerDetails {
				result[item.QuestionId] = item.Values[0]
			}

			return result
		}

		for idx, pax := range oldPassengers {
			oldPassengerData := mappingPassengerInfo(pax)
			newPassengerData := mappingPassengerInfo(passengers[idx])
			if oldPassengerData["firstName"] != newPassengerData["firstName"] || oldPassengerData["lastName"] != newPassengerData["lastName"] {
				changedContents = append(changedContents, fmt.Sprintf(
					"Passenger%d name was %s has been changed to %s.",
					idx+1,
					fmt.Sprintf("%s %s", oldPassengerData["firstName"], oldPassengerData["lastName"]),
					fmt.Sprintf("%s %s", newPassengerData["firstName"], newPassengerData["lastName"]),
				))
			}
			if oldPassengerData["nationality"] != newPassengerData["nationality"] {
				changedContents = append(changedContents, fmt.Sprintf(
					"Passenger%d nationality was %s has been changed to %s.",
					idx+1,
					oldPassengerData["nationality"],
					newPassengerData["nationality"],
				))
			}
			if oldPassengerData["dateOfBirth"] != newPassengerData["dateOfBirth"] {
				changedContents = append(changedContents, fmt.Sprintf(
					"Passenger%d DOB was %s has been changed to %s.",
					idx+1,
					oldPassengerData["dateOfBirth"],
					newPassengerData["dateOfBirth"],
				))
			}
			if oldPassengerData["passportId"] != newPassengerData["passportId"] {
				changedContents = append(changedContents, fmt.Sprintf(
					"Passenger%d Passport ID was %s has been changed to %s.",
					idx+1,
					oldPassengerData["passportId"],
					newPassengerData["passportId"],
				))
			}
			if oldPassengerData["passportExpiry"] != newPassengerData["passportExpiry"] {
				changedContents = append(changedContents, fmt.Sprintf(
					"Passenger%d Passport Expiry was %s has been changed to %s.",
					idx+1,
					oldPassengerData["passportExpiry"],
					newPassengerData["passportExpiry"],
				))
			}
		}
		activityBooking.Passengers = passengers
		activityBooking.PickupAnswers = pickupAnswers
		activityBooking.Answers = answers
	}

	bookingRequest.Paxes = request.Paxes

	activityDb.UpdateMultiTourDetailsBookingData()

	m.BookingRepository.Save(booking)
	//send email
	needSendEmail := false
	statusText := "Held"
	if booking.Status == repository.BookingStatusItineraryHold || booking.Status == repository.BookingStatusConfirmed || booking.Status == repository.BookingStatusDeferredConfirmed {
		if booking.Status == repository.BookingStatusConfirmed || booking.Status == repository.BookingStatusDeferredConfirmed {
			statusText = "Confirmed"
		}
		needSendEmail = true
	}
	m.EmailAction.SendBookingChanged(request.UserId, bookingId, changedContents, "Multi Tour Booking has been changed - confirm with supplier", statusText, needSendEmail)

	return true
}
