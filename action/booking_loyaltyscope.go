package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *BookingAction) PreserveBookingsLoyaltyScopeSingleBooking(request *model.SingleBookingScopeRequest) *model.BookingScopeResponse {

	return m.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{request.BookingId}})
}

func (m *BookingAction) PreserveBookingsLoyaltyScope(request *model.BookingScopeRequest) *model.BookingScopeResponse {

	response := &model.BookingScopeResponse{BookingIds: []int{}}

	for _, bookingId := range request.BookingIds {

		responseLocal := m.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{bookingId}})

		response.BookingIds = append(response.BookingIds, responseLocal.BookingIds...)
	}

	return response
}

func (m *BookingAction) PreserveBookingLoyaltyScopeRequest(request *model.BookingScopeRequest) *model.BookingScopeResponse {

	bookingId := request.BookingIds[0]

	booking := m.BookingRepository.Get(bookingId)
	agency := m.AgencyRepository.Get(booking.AgencyId)

	return m.PreserveBookingLoyaltyScope(booking, agency)
}

func (m *BookingAction) PreserveBookingLoyaltyScope(booking *repository.Booking, agency *repository.Agency) *model.BookingScopeResponse {

	if m.Context.Agency.IsLoyaltyActive() /*&& booking.ProductTypeId == repository.ProductTypeIdHotel*/ {

		earningContext := m.LoyaltyAction.GenerateBookingEarningContext(booking)

		fmt.Printf("CONTEXT %v \n", *earningContext)

		booking.LoyaltyScope = m.LoyaltyAction.GenerateScope(earningContext)

		if booking.LoyaltyScope != nil {

			fmt.Printf("SCOPE %v \n", *booking.LoyaltyScope)

			m.BookingRepository.UpdateLoyaltyScope(booking)

			m.LoyaltyAction.CalculatePointsPerBooking(booking, agency, utils.GetCurrentLocalCompanyTime())
		}

	}

	return &model.BookingScopeResponse{BookingIds: []int{booking.BookingId}}
}
