package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryCloneAction) UpdateItineraryHotelCustomerDetail(itinerary *repository.Itinerary, request *model.RequestCustomizeQuote2, status int) bool {
	guests := request.Guests
	firstName := guests[0].FirstName
	lastName := guests[0].LastName
	email := guests[0].Email
	mobileNumber := guests[0].MobileNumber

	adultGuests := []*model.RoomGuest{}
	childGuests := []*model.RoomGuest{}
	for _, guest := range guests {
		if guest.Type == "AD" {
			adultGuests = append(adultGuests, guest)
		}
	}
	for _, guest := range guests {
		if guest.Type == "CH" {
			childGuests = append(childGuests, guest)
		}
	}

	isMultipleHotelMode := request.IsMultiHotelMode
	multipleBookingDates := request.MultipleBookingDates
	selectedBookings := request.SelectedBookings

	for _, booking := range itinerary.Bookings {
		if isMultipleHotelMode {
			checkIn := booking.CheckIn.Format("2006-01-02")
			isMultiBooking := false
			for _, bookingDate := range multipleBookingDates {
				if bookingDate == checkIn {
					isMultiBooking = true
					break
				}
			}

			if isMultiBooking {
				//check if current booking id is in selected bookings
				bSelected := false
				for _, bookingId := range selectedBookings {
					if booking.BookingId == bookingId {
						bSelected = true
						break
					}
				}

				if !bSelected {
					//delete booking from this itinerary
					booking.ItineraryId = 0
					booking.Status = repository.BookingStatusItineraryDeleted
					m.BookingRepository.Save(booking)
					continue
				}
			}
		}
		booking.CustomerName = firstName + " " + lastName
		booking.BookingDetails.Firstname = firstName
		booking.BookingDetails.Lastname = lastName
		booking.BookingDetails.BookingEmail = email

		//set guests
		adultIdx := 0
		childrenIdx := 0
		for roomIdx, room := range booking.BookingDetails.Rooms {
			if roomIdx == 0 {
				room.Phone = mobileNumber
			}
			for _, guest := range room.Guests {
				if guest.Type == "AD" {
					roomGuest := adultGuests[adultIdx]
					guest.FirstName = roomGuest.FirstName
					guest.LastName = roomGuest.LastName

					adultIdx++
				} else {
					roomGuest := childGuests[childrenIdx]
					guest.FirstName = roomGuest.FirstName
					guest.LastName = roomGuest.LastName
					guest.Age = roomGuest.Age

					childrenIdx++
				}
			}
		}

		//create hotel booking
		booking.Status = status
		m.BookingRepository.Save(booking)
	}

	return true
}

func (m *ItineraryCloneAction) UpdateItineraryTransferCustomerDetail(itinerary *repository.Itinerary, request *model.RequestCustomizeQuote2, status int) bool {
	guests := request.Guests
	firstName := guests[0].FirstName
	lastName := guests[0].LastName
	email := guests[0].Email
	mobileNumber := guests[0].MobileNumber

	for _, transferBooking := range itinerary.TransferBookings {
		transferBooking.Firstname = firstName
		transferBooking.Lastname = lastName
		transferBooking.Telephone = mobileNumber
		transferBooking.Email = email
		transferBooking.BookingReference = ""

		transferBooking.PaidAt = utils.NullTime{Valid: false}
		transferBooking.PaymentRef = ""

		transferBookingDetail := &model.TransferDetails{}
		err := json.Unmarshal([]byte(transferBooking.DetailsJson), &transferBookingDetail)
		if err == nil {
			contact := transferBookingDetail.BookingRequest.Request.Contact
			contact.Firstname = firstName
			contact.Lastname = lastName
			contact.Telephone = mobileNumber
			contact.Email = email

			detailsJson, _ := json.Marshal(transferBookingDetail)
			transferBooking.DetailsJson = string(detailsJson)
		}

		//create transfer booking
		transferBooking.Status = status
		m.TransferBookingRepository.Save(transferBooking)
	}

	return true
}

func (m *ItineraryCloneAction) UpdateItineraryAttractionCustomerDetail(itinerary *repository.Itinerary, request *model.RequestCustomizeQuote2, status int) bool {
	guests := request.Guests
	firstName := guests[0].FirstName
	lastName := guests[0].LastName
	email := guests[0].Email
	mobileNumber := guests[0].MobileNumber

	adultGuests := []*model.RoomGuest{}
	childGuests := []*model.RoomGuest{}
	for _, guest := range guests {
		if guest.Type == "AD" {
			adultGuests = append(adultGuests, guest)
		}
	}
	for _, guest := range guests {
		if guest.Type == "CH" {
			childGuests = append(childGuests, guest)
		}
	}

	for _, booking := range itinerary.AttractionBookings {
		activityDb, _ := model.NewAttractionBookingDbFromBooking(booking)

		booking.BookingGroupCode = itinerary.Code
		booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)

		adultIdx := 0
		childrenIdx := 0
		for _, pax := range activityDb.Details.BookingRequest.Paxes {
			if pax.Type != "CHILD" {
				roomGuest := adultGuests[adultIdx]
				pax.Firstname = roomGuest.FirstName
				pax.Lastname = roomGuest.LastName

				adultIdx++
			} else {
				roomGuest := childGuests[childrenIdx]
				pax.Firstname = roomGuest.FirstName
				pax.Lastname = roomGuest.LastName
				if roomGuest.Age > 0 {
					pax.Age = roomGuest.Age
				}

				childrenIdx++
			}
		}

		activityDb.Details.BookingRequest.Email = email
		activityDb.Details.BookingRequest.Phone = mobileNumber

		activityDb.UpdateAttractionDetailsBookingData()

		//create attraction booking
		booking.Status = status
		m.BookingRepository.Save(booking)
	}

	return true
}

func (m *ItineraryCloneAction) UpdateItineraryCarRentalCustomerDetail(itinerary *repository.Itinerary, request *model.RequestCustomizeQuote2, status int) bool {
	guests := request.Guests
	firstName := guests[0].FirstName
	lastName := guests[0].LastName
	email := guests[0].Email
	mobileNumber := guests[0].MobileNumber

	for _, booking := range itinerary.CarRentalBookings {
		carRentalDb, _ := model.NewCarRentalBookingDbFromBooking(booking)

		booking.BookingGroupCode = itinerary.Code
		booking.CustomerName = fmt.Sprintf("%s %s", firstName, lastName)

		carRentalDb.Details.BookingRequest.Email = email
		carRentalDb.Details.BookingRequest.Phone = mobileNumber

		carRentalDb.Details.BookingRequest.Firstname = firstName
		carRentalDb.Details.BookingRequest.Lastname = lastName

		carRentalDb.UpdateCarRentalDetailsBookingData()

		//create attraction booking
		booking.Status = status
		m.BookingRepository.Save(booking)
	}

	return true
}
