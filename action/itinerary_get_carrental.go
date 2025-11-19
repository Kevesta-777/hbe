package action

import (
	"roomres/model"
	"roomres/model/cloning"
	"roomres/repository"
)

func (m *ItineraryAction) ProduceCarRentalBookingToClone(booking *repository.Booking) *cloning.CarRentalBooking {

	carRentalBooking := &cloning.CarRentalBooking{
		Booking:          *booking,
		CarRentalToClone: nil,
	}

	activityDb, err := model.NewCarRentalBookingDbFromBooking(booking)

	if err != nil {
		// do something
		return carRentalBooking
	}

	if activityDb.Details.BookingRequest == nil {
		return carRentalBooking
	}

	carRentalToClone := &cloning.CarRentalToClone{
		Name:              activityDb.Details.GetName(),
		FromLocation:      activityDb.Details.GetFromLocation(),
		ToLocation:        activityDb.Details.GetToLocation(),
		PickupTime:        activityDb.Details.GetPickupTime(),
		DropoffTime:       activityDb.Details.GetDropoffTime(),
		Email:             activityDb.Details.BookingRequest.Email,
		Phone:             activityDb.Details.BookingRequest.Phone,
		Firstname:         activityDb.Details.BookingRequest.Firstname,
		Lastname:          activityDb.Details.BookingRequest.Lastname,
		Birthdate:         activityDb.Details.BookingRequest.Birthdate,
		Street:            activityDb.Details.BookingRequest.Street,
		Address:           activityDb.Details.BookingRequest.Address,
		City:              activityDb.Details.BookingRequest.City,
		PostalCode:        activityDb.Details.BookingRequest.PostalCode,
		StateCode:         activityDb.Details.BookingRequest.StateCode,
		Country:           activityDb.Details.BookingRequest.Country,
		HasAdditional:     activityDb.Details.BookingRequest.HasAdditional,
		Firstname2:        activityDb.Details.BookingRequest.Firstname2,
		Lastname2:         activityDb.Details.BookingRequest.Lastname2,
		Birthdate2:        activityDb.Details.BookingRequest.Birthdate2,
		SpecialEquipPrefs: []*cloning.SpecialEquipPref{},
	}

	for _, data := range activityDb.Details.BookingRequest.SpecialEquipPrefs {
		carRentalToClone.SpecialEquipPrefs = append(carRentalToClone.SpecialEquipPrefs, &cloning.SpecialEquipPref{
			EquipType: data.EquipType,
			Quantity:  data.Quantity,
			Item:      data.Item,
		})
	}

	carRentalBooking.CarRentalToClone = carRentalToClone

	return carRentalBooking
}
