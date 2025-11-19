package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) UpdateAttractionItinerary(request *model.AttractionUpdateRequest) bool {

	bookingId := request.BookingId
	guests := request.Paxes
	booking := m.BookingRepository.Get(bookingId)
	changedContents := []string{}

	firstName := guests[0].Firstname
	lastName := guests[0].Lastname
	email := request.Email
	mobileNumber := request.Phone

	if booking.CustomerName != fmt.Sprintf("%s %s", firstName, lastName) {
		changedContents = append(changedContents, fmt.Sprintf(
			"Customer Name was %s has been changed to %s.",
			booking.CustomerName,
			fmt.Sprintf("%s %s", firstName, lastName),
		))
	}

	activityDb, _ := model.NewAttractionBookingDbFromBooking(booking)

	booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)
	bookingRequest := activityDb.Details.BookingRequest

	if bookingRequest.Email != email {
		changedContents = append(changedContents, fmt.Sprintf(
			"Email was %s has been changed to %s.",
			bookingRequest.Email,
			email,
		))
	}
	if bookingRequest.Phone != mobileNumber {
		changedContents = append(changedContents, fmt.Sprintf(
			"Mobile Number was %s has been changed to %s.",
			bookingRequest.Phone,
			mobileNumber,
		))
	}

	bookingRequest.Email = email
	bookingRequest.Phone = mobileNumber

	for idx, pax := range bookingRequest.Paxes {
		if pax.Firstname != request.Paxes[idx].Firstname || pax.Lastname != request.Paxes[idx].Lastname {
			changedContents = append(changedContents, fmt.Sprintf(
				"Passenger%d was %s has been changed to %s.",
				idx+1,
				fmt.Sprintf("%s %s", pax.Firstname, pax.Lastname),
				fmt.Sprintf("%s %s", request.Paxes[idx].Firstname, request.Paxes[idx].Lastname),
			))
		}
	}
	for idx, answer := range bookingRequest.Answers {
		if answer.Answer != request.Answers[idx].Answer {
			changedContents = append(changedContents, fmt.Sprintf(
				"Answer%d was %s has been changed to %s.",
				idx+1,
				answer.Answer,
				request.Answers[idx].Answer,
			))
		}
	}

	bookingRequest.Paxes = request.Paxes
	bookingRequest.Answers = request.Answers

	activityDb.Details.BookingRequest.Email = email
	activityDb.Details.BookingRequest.Phone = mobileNumber

	activityDb.UpdateAttractionDetailsBookingData()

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
	m.EmailAction.SendBookingChanged(request.UserId, bookingId, changedContents, "Attraction Booking has been changed - confirm with supplier", statusText, needSendEmail)

	return true
}
