package action

import (
	"roomres/repository"
)

func (m *BookingAction) ResendBookingConfirm(request *repository.BookingConfirmRequest) error {

	var booking = m.BookingRepository.Get(request.BookingId)

	if booking == nil {
		return nil
	}

	if booking.Status == repository.BookingStatusDeferredConfirmed {

		if booking.ProductTypeId == repository.ProductTypeIdHotel {
			m.EmailAction.SendAgentDeferConfirmation(request.BookingId, request.UserId)
		} else if booking.ProductTypeId == repository.ProductTypeIdTransfer {
			m.EmailAction.SendAgentTransferDeferConfirmation(request.BookingId)
		} else if booking.ProductTypeId == repository.ProductTypeIdAttraction {
			m.EmailAction.SendAgentAttractionBookingDeferConfirmation(request.BookingId, request.UserId)
		} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {
			m.EmailAction.SendAgentCarRentalBookingDeferConfirmation(request.BookingId, request.UserId)
		} else if booking.ProductTypeId == repository.ProductTypeIdMultiTour {
			m.EmailAction.SendAgentMultiTourBookingDeferConfirmation(request.BookingId, request.UserId)
		}
	} else {

		if booking.ProductTypeId == repository.ProductTypeIdHotel {
			m.EmailAction.SendAgentConfirmation(request.BookingId, request.UserId, booking.Status)
		} else if booking.ProductTypeId == repository.ProductTypeIdTransfer {
			m.EmailAction.SendTransferConfirmation(request.BookingId, booking.Status)
		} else if booking.ProductTypeId == repository.ProductTypeIdAttraction {
			m.EmailAction.SendAgentAttractionConfirmation(request.BookingId, request.UserId, booking.Status)
		} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {
			m.EmailAction.SendAgentCarRentalConfirmation(request.BookingId, request.UserId, booking.Status)
		} else if booking.ProductTypeId == repository.ProductTypeIdMultiTour {
			m.EmailAction.SendAgentMultiTourConfirmation(request.BookingId, request.UserId, booking.Status)
		}
	}

	return nil
}
