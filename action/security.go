package action

import (
	"roomres/rrcontext"

	"roomres/repository"
)

type SecurityAction struct {
	Context *rrcontext.Context

	BookingRepository          repository.IBookingRepository
	BookingItineraryRepository repository.IBookingItineraryRepository
}

func NewSecurityAction(context *rrcontext.Context) *SecurityAction {

	return &SecurityAction{
		Context: context,

		BookingRepository:          context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository: context.RepositoryFactory.CreateBookingItineraryRepository(),
	}
}

func (m *SecurityAction) GetBookingSecurityInfo(bookingId int) *repository.BookingSecurity {
	return m.BookingRepository.GetSecurity(bookingId)
}

func (m *SecurityAction) GetItinerarySecurityInfo(itineraryId int) *repository.ItinerarySecurity {
	return m.BookingItineraryRepository.GetSecurity(itineraryId)
}
