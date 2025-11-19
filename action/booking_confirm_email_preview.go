package action

import (
	"roomres/model"
	"roomres/repository"
)

func (m *BookingAction) PreviewConfirmEmail(request *repository.BookingConfirmRequest) string {

	var content string
	var booking = m.BookingRepository.Get(request.BookingId)

	if booking == nil {
		return ""
	}

	previousBookingStatus := booking.Status

	if previousBookingStatus == repository.BookingStatusDeferredConfirmed {
		previousBookingStatus = repository.BookingStatusItineraryDraft
	}

	if booking.ProductTypeId == repository.ProductTypeIdHotel {
		content = m.EmailAction.PreviewAgentConfirmationEmail(request.BookingId, request.UserId, previousBookingStatus)
	} else if booking.ProductTypeId == repository.ProductTypeIdTransfer {
		content = m.EmailAction.PreviewTransferConfirmationEmail(request.BookingId, previousBookingStatus)
	} else if booking.ProductTypeId == repository.ProductTypeIdAttraction {
		content = m.EmailAction.PreviewAgentAttractionConfirmation(request.BookingId, request.UserId, previousBookingStatus)
	} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {
		content = m.EmailAction.PreviewAgentCarRentalConfirmation(request.BookingId, request.UserId, previousBookingStatus)
	} else if booking.ProductTypeId == repository.ProductTypeIdMultiTour {
		content = m.EmailAction.PreviewAgentMultiTourConfirmation(request.BookingId, request.UserId, previousBookingStatus)
	}

	return content
}

func (m *BookingAction) MakePdfTemplate(request *repository.BookingConfirmRequest) *model.Coupon {
	coupon := &model.Coupon{}
	var booking = m.BookingRepository.Get(request.BookingId)

	if booking == nil {
		return &model.Coupon{
			Body: []byte(""),
		}
	}

	if booking.ProductTypeId == repository.ProductTypeIdHotel {
		coupon = m.EmailAction.SavePdfAgentConfirmationEmail(request.BookingId, request.UserId, booking.Status)
	} else if booking.ProductTypeId == repository.ProductTypeIdTransfer {
		coupon = m.EmailAction.SavePdfTransferConfirmationEmail(request.BookingId, booking.Status)
	} else if booking.ProductTypeId == repository.ProductTypeIdAttraction {
		coupon = m.EmailAction.SavePdfAgentAttractionConfirmation(request.BookingId, request.UserId, booking.Status)
	} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {
		coupon = m.EmailAction.SavePdfAgentCarRentalConfirmation(request.BookingId, request.UserId, booking.Status)
	} else if booking.ProductTypeId == repository.ProductTypeIdMultiTour {
		coupon = m.EmailAction.SavePdfAgentMultiTourConfirmation(request.BookingId, request.UserId, booking.Status)
	}

	return coupon
}
