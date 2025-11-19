package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) UpdateTransferItinerary(request *model.TransferUpdateRequest) bool {

	bookingId := request.BookingId
	fromType := request.FromType
	toType := request.ToType

	transferBooking := m.TransferBookingRepository.Get(bookingId)

	firstName := request.Contact.Firstname
	lastName := request.Contact.Lastname
	email := request.Contact.Email
	mobileNumber := request.Contact.Telephone
	title := request.Contact.Title

	changedContents := []string{}

	if transferBooking.Title != title || transferBooking.Firstname != firstName || transferBooking.Lastname != lastName {
		changedContents = append(changedContents, fmt.Sprintf(
			"Customer Name was %s %s %s has been changed to %s %s %s.",
			transferBooking.Title,
			transferBooking.Firstname,
			transferBooking.Lastname,
			title,
			firstName,
			lastName,
		))
	}
	if transferBooking.Email != email {
		changedContents = append(changedContents, fmt.Sprintf(
			"Email was %s has been changed to %s.",
			transferBooking.Email,
			email,
		))
	}
	if transferBooking.Telephone != mobileNumber {
		changedContents = append(changedContents, fmt.Sprintf(
			"Mobile Number was %s has been changed to %s.",
			transferBooking.Telephone,
			mobileNumber,
		))
	}

	transferBooking.Firstname = firstName
	transferBooking.Lastname = lastName

	transferBooking.Telephone = mobileNumber
	transferBooking.Email = email
	transferBooking.Title = title

	transferBookingDetail := &model.TransferDetails{}
	err := json.Unmarshal([]byte(transferBooking.DetailsJson), &transferBookingDetail)
	if err == nil {
		contact := transferBookingDetail.BookingRequest.Request.Contact
		contact.Firstname = firstName
		contact.Lastname = lastName
		contact.Telephone = mobileNumber
		contact.Email = email
		contact.Title = title

		transfer := transferBookingDetail.BookingRequest.Request.Transfers[0]

		if fromType == "htl" {
			//transfer.FromDetails.Accommodation = request.Accommodation
		} else if fromType == "air" {
			oldFlight := transfer.FromDetails.Flight

			if oldFlight.FlightNumber != request.Flight.FlightNumber {
				changedContents = append(changedContents, fmt.Sprintf(
					"Flight Number was %s has been changed to %s.",
					oldFlight.FlightNumber,
					request.Flight.FlightNumber,
				))
			}

			if oldFlight.ArrivalDateTime != request.Flight.ArrivalDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Arrival Time was %s has been changed to %s.",
					oldFlight.ArrivalDateTime,
					request.Flight.ArrivalDateTime,
				))
			}

			if oldFlight.DepartureDateTime != request.Flight.DepartureDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Departure Time was %s has been changed to %s.",
					oldFlight.DepartureDateTime,
					request.Flight.DepartureDateTime,
				))
			}

			if oldFlight.DestinationAirport != request.Flight.DestinationAirport {
				changedContents = append(changedContents, fmt.Sprintf(
					"Destination Airport was %s has been changed to %s.",
					oldFlight.DestinationAirport,
					request.Flight.DestinationAirport,
				))
			}

			if oldFlight.OriginAirport != request.Flight.OriginAirport {
				changedContents = append(changedContents, fmt.Sprintf(
					"Original Airport was %s has been changed to %s.",
					oldFlight.OriginAirport,
					request.Flight.OriginAirport,
				))
			}

			if oldFlight.Terminal != request.Flight.Terminal {
				changedContents = append(changedContents, fmt.Sprintf(
					"Terminal was %s has been changed to %s.",
					oldFlight.Terminal,
					request.Flight.Terminal,
				))
			}

			transfer.FromDetails.Flight = request.Flight
		} else if fromType == "prt" {
			oldPrt := transfer.FromDetails.Cruise

			if oldPrt.ArrivalDateTime != request.Cruise.ArrivalDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Arrival Time was %s has been changed to %s.",
					oldPrt.ArrivalDateTime,
					request.Cruise.ArrivalDateTime,
				))
			}

			if oldPrt.CruiseLine != request.Cruise.CruiseLine {
				changedContents = append(changedContents, fmt.Sprintf(
					"Cruise Line was %s has been changed to %s.",
					oldPrt.CruiseLine,
					request.Cruise.CruiseLine,
				))
			}

			if oldPrt.CruiseTerminal != request.Cruise.CruiseTerminal {
				changedContents = append(changedContents, fmt.Sprintf(
					"Cruise Terminal was %s has been changed to %s.",
					oldPrt.CruiseTerminal,
					request.Cruise.CruiseTerminal,
				))
			}

			if oldPrt.DepartureDateTime != request.Cruise.DepartureDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Departure Time was %s has been changed to %s.",
					oldPrt.DepartureDateTime,
					request.Cruise.DepartureDateTime,
				))
			}

			if oldPrt.ShipName != request.Cruise.ShipName {
				changedContents = append(changedContents, fmt.Sprintf(
					"Ship Name was %s has been changed to %s.",
					oldPrt.ShipName,
					request.Cruise.ShipName,
				))
			}

			transfer.FromDetails.Cruise = request.Cruise
		}

		if toType == "htl" {
			//transfer.ToDetails.Accommodation = request.Accommodation
		} else if toType == "air" {
			oldFlight := transfer.ToDetails.Flight

			if oldFlight.FlightNumber != request.Flight.FlightNumber {
				changedContents = append(changedContents, fmt.Sprintf(
					"Flight Number was %s has been changed to %s.",
					oldFlight.FlightNumber,
					request.Flight.FlightNumber,
				))
			}

			if oldFlight.ArrivalDateTime != request.Flight.ArrivalDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Arrival Time was %s has been changed to %s.",
					oldFlight.ArrivalDateTime,
					request.Flight.ArrivalDateTime,
				))
			}

			if oldFlight.DepartureDateTime != request.Flight.DepartureDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Departure Time was %s has been changed to %s.",
					oldFlight.DepartureDateTime,
					request.Flight.DepartureDateTime,
				))
			}

			if oldFlight.DestinationAirport != request.Flight.DestinationAirport {
				changedContents = append(changedContents, fmt.Sprintf(
					"Destination Airport was %s has been changed to %s.",
					oldFlight.DestinationAirport,
					request.Flight.DestinationAirport,
				))
			}

			if oldFlight.OriginAirport != request.Flight.OriginAirport {
				changedContents = append(changedContents, fmt.Sprintf(
					"Original Airport was %s has been changed to %s.",
					oldFlight.OriginAirport,
					request.Flight.OriginAirport,
				))
			}

			if oldFlight.Terminal != request.Flight.Terminal {
				changedContents = append(changedContents, fmt.Sprintf(
					"Terminal was %s has been changed to %s.",
					oldFlight.Terminal,
					request.Flight.Terminal,
				))
			}

			transfer.ToDetails.Flight = request.Flight
		} else if toType == "prt" {
			oldPrt := transfer.ToDetails.Cruise

			if oldPrt.ArrivalDateTime != request.Cruise.ArrivalDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Arrival Time was %s has been changed to %s.",
					oldPrt.ArrivalDateTime,
					request.Cruise.ArrivalDateTime,
				))
			}

			if oldPrt.CruiseLine != request.Cruise.CruiseLine {
				changedContents = append(changedContents, fmt.Sprintf(
					"Cruise Line was %s has been changed to %s.",
					oldPrt.CruiseLine,
					request.Cruise.CruiseLine,
				))
			}

			if oldPrt.CruiseTerminal != request.Cruise.CruiseTerminal {
				changedContents = append(changedContents, fmt.Sprintf(
					"Cruise Terminal was %s has been changed to %s.",
					oldPrt.CruiseTerminal,
					request.Cruise.CruiseTerminal,
				))
			}

			if oldPrt.DepartureDateTime != request.Cruise.DepartureDateTime {
				changedContents = append(changedContents, fmt.Sprintf(
					"Departure Time was %s has been changed to %s.",
					oldPrt.DepartureDateTime,
					request.Cruise.DepartureDateTime,
				))
			}

			if oldPrt.ShipName != request.Cruise.ShipName {
				changedContents = append(changedContents, fmt.Sprintf(
					"Ship Name was %s has been changed to %s.",
					oldPrt.ShipName,
					request.Cruise.ShipName,
				))
			}

			transfer.ToDetails.Cruise = request.Cruise
		}

		detailsJson, _ := json.Marshal(transferBookingDetail)
		transferBooking.DetailsJson = string(detailsJson)
	}

	m.TransferBookingRepository.Save(transferBooking)

	//send email
	needSendEmail := false
	statusText := "Held"
	if transferBooking.Status == repository.BookingStatusItineraryHold || transferBooking.Status == repository.BookingStatusConfirmed || transferBooking.Status == repository.BookingStatusDeferredConfirmed {
		if transferBooking.Status == repository.BookingStatusConfirmed || transferBooking.Status == repository.BookingStatusDeferredConfirmed {
			statusText = "Confirmed"
		}
		needSendEmail = true
	}
	m.EmailAction.SendBookingChanged(request.UserId, bookingId, changedContents, "Transfer Booking has been changed - confirm with supplier", statusText, needSendEmail)

	return true
}
