package action

import (
	"roomres/action/email"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type GeneralBookingAction struct {
	Context *rrcontext.Context

	BookingRepository repository.IBookingRepository
	EmailAction       *email.EmailAction
}

func NewGeneralBookingAction(context *rrcontext.Context) *GeneralBookingAction {

	return &GeneralBookingAction{
		Context: context,

		EmailAction: email.NewEmailAction(context),

		BookingRepository: context.RepositoryFactory.CreateBookingRepository(),
	}
}

func (m *GeneralBookingAction) GenerateCoupon(bookingId int) *model.Coupon {

	booking := m.BookingRepository.Get(bookingId)

	switch booking.ProductTypeId {
	case repository.ProductTypeIdHotel:
		return m.EmailAction.GenerateCustomerCoupon(bookingId)
	case repository.ProductTypeIdAttraction:
		return m.EmailAction.GenerateCustomerAttractionCoupon(bookingId)
	case repository.ProductTypeIdTransfer:
		return m.EmailAction.GenerateCustomerTransferCoupon(bookingId)
	case repository.ProductTypeIdCarRental:
		return m.EmailAction.GenerateCustomerCarRentalCoupon(bookingId)
	case repository.ProductTypeIdMultiTour:
		return m.EmailAction.GenerateCustomerMultiTourCoupon(bookingId)
	}

	return nil
}
