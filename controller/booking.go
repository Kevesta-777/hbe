package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type BookingController struct {
	Context *rrcontext.Context

	BookingAction   *action.BookingAction
	ItineraryAction *action.ItineraryAction
}

func NewBookingController(context *rrcontext.Context) *BookingController {
	return &BookingController{
		Context:         context,
		BookingAction:   action.NewBookingAction(context),
		ItineraryAction: action.NewItineraryAction(context),
	}
}

func (m *BookingController) GenerateBookingReport(request *model.BookingReportRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.GenerateBookingReport(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) GenerateBookingReportDownload(request *model.BookingReportRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.GenerateBookingReportDownload(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) ChangeBooking(request *model.BookingChangeRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	booking := m.BookingAction.GetBooking(request.BookingId)

	if request.AgencyId != booking.AgencyId {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "401 Access Denied"},
		}
	}

	response := m.BookingAction.ChangeBooking(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) AgentBookingCancelRequest(request *model.BookingCancelRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	booking := m.BookingAction.GetBooking(request.BookingId)

	if request.AgencyId != booking.AgencyId {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.AgentBookingCancelRequest(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) ResendBookingConfirm(request *repository.BookingConfirmRequest) *JsonResponse {

	booking := m.BookingAction.GetBooking(request.BookingId)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.ResendBookingConfirm(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) PreviewConfirmEmail(request *repository.BookingConfirmRequest) *JsonResponse {

	booking := m.BookingAction.GetBooking(request.BookingId)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.PreviewConfirmEmail(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) SavePdfConfirmEmail(request *repository.BookingConfirmRequest) *JsonResponse {

	booking := m.BookingAction.GetBooking(request.BookingId)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	coupon := m.BookingAction.MakePdfTemplate(request)

	return &JsonResponse{
		Body: coupon,
	}
}

func (m *BookingController) SendEmailofHCN(request *model.SendEmailofHCNRequest) *JsonResponse {

	booking := m.BookingAction.GetBooking(request.BookingId)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.SendEmailofHCN(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *BookingController) MakeBookingCouponForAdmin(request *model.BookingCouponRequest) *JsonResponse {

	booking := m.BookingAction.GetBooking(request.BookingId)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	coupon := m.BookingAction.MakeCoupon(request)

	return &JsonResponse{
		Body: coupon,
	}
}

func (m *BookingController) HotelBookingCancel(id int) *JsonResponse {

	booking := m.BookingAction.HotelBookingCancel(id)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body: booking,
	}
}

func (m *BookingController) ClickToCapture(request *model.BookingClickToCaptureRequest) *JsonResponse {

	res := m.ItineraryAction.ClickToCapture(request.ItineraryId, request.BookingId)

	if res == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body: &model.BookingClickToCaptureResponse{
			Success: res.Success,
			Message: res.Message,
		},
	}
}
