package action

import (
	"roomres/model"
)

func (m *BookingAction) SendEmailofHCN(request *model.SendEmailofHCNRequest) error {

	var booking = m.BookingRepository.Get(request.BookingId)

	if booking == nil {
		return nil
	}

	m.EmailAction.SendEmailofHCN(request.BookingId, request.UserId, request.Hcn)

	return nil
}
