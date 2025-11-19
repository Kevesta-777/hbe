package controller

import "roomres/model"

func (m *BookingController) UpdateBooking(request *model.BookingUpdateRequest) *JsonResponse {

	response := m.BookingAction.UpdateBooking(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) UpdateHcnSentAt(request *model.BookingUpdateHcnSentAtRequest) *JsonResponse {

	response := m.BookingAction.UpdateHcnSentAt(request)

	return &JsonResponse{
		Body: response,
	}
}
func (m *BookingController) UpdatePayDateAndType(request *model.UpdatePayDateAndTypeRequest) *JsonResponse {

	response := m.BookingAction.UpdatePayDateAndType(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) UpdateTransferBooking(request *model.BookingUpdateRequest) *JsonResponse {

	response := m.BookingAction.UpdateTransferBooking(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) GetPayLaterBookings(request *model.GetPayLaterBookingsRequest) *JsonResponse {

	response := m.BookingAction.GetPayLaterBookings(request)

	return &JsonResponse{
		Body: response,
	}

}

func (m *BookingController) UpdateBookingRoomDetails(request *model.BookingUpdateRoomDetailsRequest) *JsonResponse {

	response := m.BookingAction.UpdateBookingRoomDetails(request)

	return &JsonResponse{
		Body: response,
	}

}

func (m *BookingController) DeleteBookingRoom(roomId int, request *model.BookingUpdateRoomDetailsRequest) *JsonResponse {

	response := m.BookingAction.DeleteBookingRoom(roomId, request)

	return &JsonResponse{
		Body: response,
	}

}

func (m *BookingController) AddBookingNote(request *model.BookingAddNoteRequest) *JsonResponse {

	response := m.BookingAction.AddBookingNote(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) GetBookingsWithUpcomingPayment(request *model.BookingSearchForUpcomingPayment) *JsonResponse {

	response := m.BookingAction.GetBookingsWithUpcomingPayment(request)

	return &JsonResponse{
		Body: response,
	}
}
