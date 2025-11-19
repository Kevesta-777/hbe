package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	roomresutils "roomres/utils"
)

func (m *BookingAction) AgentBookingCancelRequest(request *model.BookingCancelRequest) *model.BookingCancelResponse {

	booking := m.BookingRepository.Get(request.BookingId)

	booking.Status = repository.BookingStatusAgentRequestCancellation
	m.BookingRepository.Save(booking)

	m.EmailAction.SendAgentCancelationRequest(booking.BookingId, request.UserId)

	m.Context.Log.LogEvent(roomresutils.EventTypeError, "AgentBookingCancelRequest - cancellation requested", fmt.Sprint(request))

	return &model.BookingCancelResponse{Success: 1}
}
