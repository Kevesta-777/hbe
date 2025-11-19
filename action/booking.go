package action

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *BookingAction) GetBooking(bookingId int) *repository.Booking {

	return m.BookingRepository.Get(bookingId)

}

func (m *BookingAction) MakeCoupon(request *model.BookingCouponRequest) *model.Coupon {
	// make coupon booking logic
	coupon := m.EmailAction.GenerateCustomerCoupon(request.BookingId)
	return coupon
}
func (m *BookingAction) HotelBookingCancel(id int) *model.CancelResultBooking {
	// make coupon booking logic
	booking := m.BookingRepository.Get(id)
	failedCount := 0
	if booking.ProductTypeId == repository.ProductTypeIdHotel {
		// request cancellation
		bookingCancelRequest := &models.BookingCancelRequest{}
		bookingCancelRequest.AgencyId = booking.AgencyId
		bookingCancelRequest.ProviderId = booking.ProviderId
		bookingCancelRequest.Email = "bookings@room-res.com"
		bookingCancelRequest.Ref = booking.ProviderBookingRef
		bookingCancelRequest.InternalRef = fmt.Sprintf("%d", booking.BookingId)
		bookingCancelRequest.RoomConfirmationRefs = []string{}
		for _, room := range booking.BookingDetails.Rooms {
			bookingCancelRequest.RoomConfirmationRefs = append(bookingCancelRequest.RoomConfirmationRefs, fmt.Sprintf("%d", room.ConfirmationRef))
		}
		var bookingCancelResponse *models.BookingCancelResponse = m.HbeClient.CancelBooking(bookingCancelRequest)
		if bookingCancelResponse == nil || bookingCancelResponse.Status != "200" {
			// send failed cancellation email
			// skip
			//cxlError = true
			failedCount++
			fmt.Printf("failed hotel booking cancel %d \n", booking.BookingId)
			return nil
		}
		for i, roomCancellationRef := range bookingCancelResponse.RoomCancelRefs {
			booking.BookingDetails.Rooms[i].CancellationRef = roomCancellationRef
		}
		booking.CancelRef = bookingCancelResponse.CancelRef

		m.BookingRepository.Save(booking)

		if models.IsConfirmationCancellationRequired(booking.ProviderId) {

			time.Sleep(time.Duration(10) * time.Second)

			// confirmed requested cancelltion
			bookingCancelConfirmationRequest := &models.BookingCancelConfirmationRequest{}
			bookingCancelConfirmationRequest.AgencyId = booking.AgencyId
			bookingCancelConfirmationRequest.ProviderId = booking.ProviderId
			bookingCancelConfirmationRequest.Ref = booking.ProviderBookingRef
			bookingCancelConfirmationRequest.InternalRef = fmt.Sprintf("%d", booking.BookingId)

			if bookingCancelResponse.Refund != nil {
				bookingCancelConfirmationRequest.Refund = bookingCancelResponse.Refund
			}

			bookingCancelConfirmationRequest.RoomConfirmationRefs = []string{}
			for _, room := range booking.BookingDetails.Rooms {
				bookingCancelConfirmationRequest.RoomConfirmationRefs = append(bookingCancelConfirmationRequest.RoomConfirmationRefs, fmt.Sprintf("%d", room.ConfirmationRef))
			}

			if bookingCancelResponse != nil {
				bookingCancelConfirmationRequest.CancelRef = bookingCancelResponse.CancelRef
			}

			var bookingCancelConfirmResponse *models.BookingCancelConfirmationResponse = m.HbeClient.CancelBookingConfirm(bookingCancelConfirmationRequest)

			if bookingCancelConfirmResponse == nil || bookingCancelConfirmResponse.Status != "200" {
				failedCount++
				fmt.Printf("failed hotel booking cancel in confirm %d \n", booking.BookingId)
				return nil
			}

			for i, roomCancellationRef := range bookingCancelConfirmResponse.RoomCancelRefs {
				booking.BookingDetails.Rooms[i].CancellationRef = roomCancellationRef
			}

			m.BookingRepository.Save(booking)
		}

		booking.Status = repository.BookingStatusCancelled
		booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}
		m.BookingRepository.Save(booking)

		if booking.ProviderId == models.DirectSupplier {
			//send cancellation email for DS
			m.EmailAction.SendCancellationEmailToArrivia(booking.BookingId)
		}

		tempBooking := &model.CancelResultBooking{
			BookingId:          booking.BookingId,
			AgencyId:           booking.AgencyId,
			UserId:             booking.UserId,
			HotelId:            booking.HotelId,
			HotelExternalCode:  booking.HotelExternalCode,
			Status:             booking.Status,
			Email:              booking.Email,
			CustomerName:       booking.CustomerName,
			ProviderId:         booking.ProviderId,
			ProviderBookingRef: booking.ProviderBookingRef,
		}
		return tempBooking

	} else if booking.ProductTypeId == repository.ProductTypeIdAttraction {

		cancelResponse := m.AttractionAction.CancelAttraction(booking)

		if cancelResponse.Success == 1 {

			booking.Status = repository.BookingStatusCancelled
			booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}

			m.BookingRepository.Save(booking)

			tempBooking := &model.CancelResultBooking{
				BookingId:          booking.BookingId,
				AgencyId:           booking.AgencyId,
				UserId:             booking.UserId,
				HotelId:            booking.HotelId,
				HotelExternalCode:  booking.HotelExternalCode,
				Status:             booking.Status,
				Email:              booking.Email,
				CustomerName:       booking.CustomerName,
				ProviderId:         booking.ProviderId,
				ProviderBookingRef: booking.ProviderBookingRef,
			}
			return tempBooking
		}

		return nil
	} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {
		cancelResponse := m.CarRentalAction.CancelCarRental(booking)
		if cancelResponse.Success == 1 {
			booking.Status = repository.BookingStatusCancelled
			booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}

			m.BookingRepository.Save(booking)

			tempBooking := &model.CancelResultBooking{
				BookingId:          booking.BookingId,
				AgencyId:           booking.AgencyId,
				UserId:             booking.UserId,
				HotelId:            booking.HotelId,
				HotelExternalCode:  booking.HotelExternalCode,
				Status:             booking.Status,
				Email:              booking.Email,
				CustomerName:       booking.CustomerName,
				ProviderId:         booking.ProviderId,
				ProviderBookingRef: booking.ProviderBookingRef,
			}
			return tempBooking
		}
		return nil
	} else if booking.ProductTypeId == repository.ProductTypeIdMultiTour {

		cancelResponse := m.MultiTourAction.CancelMultiTour(booking)

		if cancelResponse.Success == 1 {

			booking.Status = repository.BookingStatusCancelled
			booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}

			m.BookingRepository.Save(booking)

			tempBooking := &model.CancelResultBooking{
				BookingId:          booking.BookingId,
				AgencyId:           booking.AgencyId,
				UserId:             booking.UserId,
				HotelId:            booking.HotelId,
				HotelExternalCode:  booking.HotelExternalCode,
				Status:             booking.Status,
				Email:              booking.Email,
				CustomerName:       booking.CustomerName,
				ProviderId:         booking.ProviderId,
				ProviderBookingRef: booking.ProviderBookingRef,
			}
			return tempBooking
		}

		return nil
	} else {
		return nil
	}

	return nil
}
