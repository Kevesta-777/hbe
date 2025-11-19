package carrental

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *CarRentalAction) CreateCarRentalBooking(request *model.CarRentalBookingRequest, status int) *repository.Booking {

	user := m.UserRepository.Get(request.UserId)
	agency := m.AgencyRepository.Get(request.AgencyId)

	totalPrice := request.Total
	guestTotalPrice := request.GuestTotalPrice

	details := &model.CarRentalDetails{BookingRequest: request}
	from, _ := time.Parse("2006-01-02T15:04:05", request.From)
	to, _ := time.Parse("2006-01-02T15:04:05", request.To)

	currentUtcTime := time.Now().UTC()

	carrentalBooking := &repository.Booking{
		AgencyId:           request.AgencyId,
		UserId:             request.UserId,
		ProfileId:          agency.ProfileId,
		AffiliateProfileId: agency.AffiliateProfileId,
		ProviderId:         CarRentalProviderId,
		ProductTypeId:      repository.ProductTypeIdCarRental,

		Status: status,

		ItineraryId:        request.ItineraryId,
		BookingGroupCode:   request.BookingGroupCode,
		ProviderBookingRef: "",

		HotelId:  repository.HotelId_CarHire, //263088, // dummy hotel id
		RoomType: "carrental",

		Email:        user.Email,
		CustomerName: fmt.Sprintf("%s %s", request.Firstname, request.Lastname),

		CheckIn:  from,
		CheckOut: to,

		Total:           totalPrice,
		GuestTotalPrice: guestTotalPrice,

		SpecialRequest: "",

		BookingDetails: &repository.BookingDetails{},

		CreatedAt: currentUtcTime,
		UpdatedAt: currentUtcTime,
	}

	bookingDb := &model.CarRentalBookingDb{Booking: carrentalBooking, Details: details}

	err := bookingDb.UpdateCarRentalDetailsBookingData()

	if err != nil {
		fmt.Printf("bookingDb.UpdateCarRentalDetailsBookingData error %s \n", err)
	}

	return bookingDb.Booking
}

func (m *CarRentalAction) CreateCarRental(request *model.CarRentalBookingRequest, status int) {

	carrentalBooking := m.CreateCarRentalBooking(request, repository.BookingStatusNew)

	carrentalBooking.Status = status

	m.BookingRepository.Save(carrentalBooking)
}
