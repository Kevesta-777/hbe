package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryCloneAction) UpdateItineraryCarRentals(itinerary *repository.Itinerary, request *model.ItineraryCloneRequest) bool {

	if request.CarRentals != nil {

		for _, booking := range itinerary.CarRentalBookings {

			oldId := booking.BookingId
			var bookingContact *model.BookingContact = nil
			for _, temp := range request.CarRentals {
				if temp.Id == oldId {
					bookingContact = temp
					break
				}
			}

			if bookingContact == nil ||
				bookingContact.CarRentalToClone == nil {
				return false
			}

			carRentalToClone := bookingContact.CarRentalToClone

			booking.BookingGroupCode = itinerary.Code
			booking.CustomerName = fmt.Sprintf("%s %s", carRentalToClone.Firstname, carRentalToClone.Lastname)
			booking.Email = m.Context.Agency.Email
			booking.Status = 100
			booking.ProviderBookingRef = ""

			booking.PaidAt = utils.NullTime{Valid: false}
			booking.PaymentRef = ""

			activityDb, err := model.NewCarRentalBookingDbFromBooking(booking)

			if err != nil {
				return false
			}
			activityDb.Details.BookingRequest.ItineraryId = itinerary.Id

			activityDb.Details.BookingRequest.Firstname = carRentalToClone.Firstname
			activityDb.Details.BookingRequest.Lastname = carRentalToClone.Lastname
			activityDb.Details.BookingRequest.Email = carRentalToClone.Email
			activityDb.Details.BookingRequest.Phone = carRentalToClone.Phone
			activityDb.Details.BookingRequest.Birthdate = carRentalToClone.Birthdate
			activityDb.Details.BookingRequest.Street = carRentalToClone.Street
			activityDb.Details.BookingRequest.Address = carRentalToClone.Address
			activityDb.Details.BookingRequest.City = carRentalToClone.City
			activityDb.Details.BookingRequest.PostalCode = carRentalToClone.PostalCode
			activityDb.Details.BookingRequest.StateCode = carRentalToClone.StateCode
			activityDb.Details.BookingRequest.HasAdditional = carRentalToClone.HasAdditional
			activityDb.Details.BookingRequest.Firstname2 = carRentalToClone.Firstname2
			activityDb.Details.BookingRequest.Lastname2 = carRentalToClone.Lastname2
			activityDb.Details.BookingRequest.Birthdate2 = carRentalToClone.Address
			activityDb.Details.BookingRequest.SpecialEquipPrefs = []*model.SpecialEquipPref{}

			for _, data := range carRentalToClone.SpecialEquipPrefs {
				activityDb.Details.BookingRequest.SpecialEquipPrefs = append(activityDb.Details.BookingRequest.SpecialEquipPrefs, &model.SpecialEquipPref{
					EquipType: data.EquipType,
					Quantity:  data.Quantity,
					Item:      data.Item,
				})
			}

			activityDb.Details.ConfirmationResponse = nil
			activityDb.Details.CancellationResponse = nil

			activityDb.UpdateCarRentalDetailsBookingData()

			//create attraction booking
			m.BookingRepository.Save(booking)
		}

	}

	return true
}
