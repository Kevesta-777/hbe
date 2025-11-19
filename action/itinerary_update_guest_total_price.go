package action

import (
	"roomres/model"
)

func (m *ItineraryAction) UpdateGuestTotalPrice(request *model.RequestItineraryUpdateGuestTotalPrice) *model.ResponseItineraryUpdateGuestTotalPrice {
	return &model.ResponseItineraryUpdateGuestTotalPrice{
		Updated:         m.BookingRepository.UpdateGuestTotalPrice(request.BookingId, request.GuestTotalPrice),
		GuestTotalPrice: request.GuestTotalPrice,
	}
}
