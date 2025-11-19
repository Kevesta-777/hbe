package multitour

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *MultiTourAction) CreateMultiTourBooking(request *model.MultiTourBookingRequest, status int) *repository.Booking {
	passenger := request.Paxes[0]
	//get first name and last name

	user := m.UserRepository.Get(request.UserId)
	agency := m.AgencyRepository.Get(request.AgencyId)

	totalPrice := request.Total
	guestTotalPrice := request.GuestTotalPrice

	_, activityDetail := m.BokunApiClient.GetActivityDetail(request.ActivityId)
	from, _ := time.Parse("2006-01-02", request.From)
	to, _ := time.Parse("2006-01-02", request.To)

	details := &model.MultiTourDetails{
		BookingRequest:         request,
		ActivityDetail:         activityDetail,
		CancellationPolicyText: m.GenerateCancellationPolicyText(from, activityDetail.CancellationPolicy),
	}

	currentUtcTime := time.Now().UTC()

	multitourBooking := &repository.Booking{

		AgencyId:           request.AgencyId,
		UserId:             request.UserId,
		ProfileId:          agency.ProfileId,
		AffiliateProfileId: agency.AffiliateProfileId,
		ProviderId:         MultiTourProviderId,
		ProductTypeId:      repository.ProductTypeIdMultiTour,

		Status: status,

		ItineraryId:        request.ItineraryId,
		BookingGroupCode:   request.BookingGroupCode,
		ProviderBookingRef: "",

		HotelId:  repository.HotelId_MultiTour, //263088, // dummy hotel id
		RoomType: "multitour",

		Email:        user.Email,
		CustomerName: fmt.Sprintf("%s %s", passenger.Firstname, passenger.Lastname),

		CheckIn:  from,
		CheckOut: to,

		Total:           totalPrice,
		GuestTotalPrice: guestTotalPrice,
		// DepositTotal:    totalPrice * MultiTourDepositRate,

		HotelExternalCode: request.HotelExternalCode,

		SpecialRequest: "",

		BookingDetails: &repository.BookingDetails{},

		CreatedAt: currentUtcTime,
		UpdatedAt: currentUtcTime,
	}

	bookingDb := &model.MultiTourBookingDb{Booking: multitourBooking, Details: details}

	err := bookingDb.UpdateMultiTourDetailsBookingData()

	if err != nil {
		fmt.Printf("bookingDb.UpdateMultiTourDetailsBookingData error %s \n", err)
	}

	return bookingDb.Booking
}

func (m *MultiTourAction) CreateMultiTour(request *model.MultiTourBookingRequest, status int) {

	multitourBooking := m.CreateMultiTourBooking(request, repository.BookingStatusNew)

	multitourBooking.Status = status

	m.BookingRepository.Save(multitourBooking)
}
