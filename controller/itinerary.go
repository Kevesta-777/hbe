package controller

import (
	"fmt"
	"roomres/action"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type ItineraryController struct {
	Context *rrcontext.Context

	ItineraryAction                *action.ItineraryAction
	PriceChangeLogAction           *action.PriceChangeLogAction
	ItineraryTemplateAction        *action.ItineraryTemplateAction
	ItineraryCloneAction           *action.ItineraryCloneAction
	ItineraryCustomerUrlAction     *action.ItineraryCustomerUrlAction
	ItineraryCustomerQuotesAction  *action.ItineraryCustomerQuotesAction
	ItineraryAttractionQuoteAction *action.ItineraryAttractionQuoteAction
	ItineraryRangeAction           *action.ItineraryRangeAction
	PaymentAction                  *action.PaymentAction
	BookingAction                  *action.BookingAction
	SecurityAction                 *action.SecurityAction
	SearchFilterAction             *action.SearchFilterAction
}

func NewItineraryController(context *rrcontext.Context) *ItineraryController {
	return &ItineraryController{
		Context: context,

		ItineraryAction:                action.NewItineraryAction(context),
		PriceChangeLogAction:           action.NewPriceChangeLogAction(context),
		ItineraryTemplateAction:        action.NewItineraryTemplateAction(context),
		ItineraryCustomerUrlAction:     action.NewItineraryCustomerUrlAction(context),
		ItineraryCloneAction:           action.NewItineraryCloneAction(context),
		ItineraryCustomerQuotesAction:  action.NewItineraryCustomerQuotesAction(context),
		ItineraryRangeAction:           action.NewItineraryRangeAction(context),
		PaymentAction:                  action.NewPaymentAction(context),
		BookingAction:                  action.NewBookingAction(context),
		SecurityAction:                 action.NewSecurityAction(context),
		SearchFilterAction:             action.NewSearchFilterAction(context),
		ItineraryAttractionQuoteAction: action.NewItineraryAttractionQuoteAction(context),
	}
}

func (m *ItineraryController) ConfirmItinerary(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	// check permissions
	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if itineraryRequest.PaymentMethodId > 0 {
		paymentMethod := m.PaymentAction.GetPaymentMethod(itineraryRequest.PaymentMethodId)

		if paymentMethod.AgencyId != m.Context.Agency.Id {
			return &JsonResponse{
				Error: &JsonResponseError{Message: "Operation is not allowed"},
			}
		}
	}

	if itineraryRequest.SecondaryPayment {
		return &JsonResponse{
			Body: m.ItineraryAction.ChargeSecondaryPayment(itineraryRequest),
		}
	} else {
		return &JsonResponse{
			Body: m.ItineraryAction.ConfirmItinerary(itineraryRequest),
		}
	}
}

func (m *ItineraryController) ConfirmSingleBooking(bookingRequest *repository.ConfirmSingleBookingRequest) *JsonResponse {
	bookingRequest.UserId = m.Context.User.Id
	itineraryConfirmation := m.ItineraryAction.ConfirmSingleBooking(bookingRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) ConfirmSingleBookingByAdmin(bookingRequest *repository.ConfirmSingleBookingRequest) *JsonResponse {
	bookingRequest.UserId = m.Context.User.Id
	itineraryConfirmation := m.ItineraryAction.ConfirmSingleBookingByAdmin(bookingRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) ConfirmSingleTransfer(bookingRequest *repository.ConfirmSingleBookingRequest) *JsonResponse {
	bookingRequest.UserId = m.Context.User.Id
	itineraryConfirmation := m.ItineraryAction.ConfirmSingleTransfer(bookingRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) FinalizeItineraryHold(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.FinalizeItineraryHold(itineraryRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) HoldItinerary(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.HoldItinerary(itineraryRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) DeferItinerary(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if !m.Context.Agency.SettingsCheckDeferred() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.DeferItinerary(itineraryRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) DeleteItineraryBooking(itineraryBookingRequest *repository.ItineraryBookingRequest) *JsonResponse {

	// check permissions
	if itineraryBookingRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.DeleteItineraryBooking(itineraryBookingRequest)

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)
	m.SetAttractionDetail(itinerary)
	m.SetCarRentalDetail(itinerary)
	m.SetMultiTourDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) CancelItineraryBooking(itineraryBookingRequest *repository.ItineraryBookingRequest) *JsonResponse {

	// check permissions

	if itineraryBookingRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.CancelItineraryBooking(itineraryBookingRequest)

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)
	m.SetAttractionDetail(itinerary)
	m.SetCarRentalDetail(itinerary)
	m.SetMultiTourDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) AddBookingToItinerary(itineraryRequest *repository.ItineraryCreationRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.AddBookingToItinerary(itineraryRequest)

	if itineraryRequest.ExpiredBookingId != 0 {
		//remove booking from itinerary
		itinerary = m.ItineraryAction.DeleteItineraryBooking(&repository.ItineraryBookingRequest{
			AgencyId:    itineraryRequest.AgencyId,
			UserId:      itineraryRequest.UserId,
			ItineraryId: itineraryRequest.Itinerary.Id,
			BookingId:   itineraryRequest.ExpiredBookingId,
		})
	}

	if err == nil {
		return &JsonResponse{
			Body: itinerary,
		}
	} else {
		return &JsonResponse{
			Body:  nil,
			Error: &JsonResponseError{Message: err.Error()},
		}
	}
}

func (m *ItineraryController) AddTransferBookingToItinerary(itineraryRequest *model.TransferItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.AddTransferBookingToItinerary(itineraryRequest)

	if err == nil {
		return &JsonResponse{
			Body: itinerary,
		}
	} else {
		return &JsonResponse{
			Body:  nil,
			Error: &JsonResponseError{Message: err.Error()},
		}
	}
}

func (m *ItineraryController) AddBookingHoldToItinerary(itineraryRequest *repository.ItineraryCreationRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.AddBookingHoldToItinerary(itineraryRequest)

	if err == nil {
		return &JsonResponse{
			Body: itinerary,
		}
	} else {
		return &JsonResponse{
			Body:  nil,
			Error: &JsonResponseError{Message: err.Error()},
		}
	}
}

func (m *ItineraryController) SearchItineraries(itinerarySearchRequest *model.ItinerarySearchRequest) *JsonResponse {

	if itinerarySearchRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerarySearchResponse := m.ItineraryAction.SearchItineraries(itinerarySearchRequest)

	return &JsonResponse{
		Body: itinerarySearchResponse,
	}
}

func (m *ItineraryController) SearchItinerariesTemplates(itinerarySearchRequest *model.ItineraryTemplateSearchRequest) *JsonResponse {

	if itinerarySearchRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerarySearchResponse := m.ItineraryAction.SearchItinerariesTemplates(itinerarySearchRequest)

	return &JsonResponse{
		Body: itinerarySearchResponse,
	}
}

func (m *ItineraryController) ChangeItinerary(itineraryChangeRequest *model.ItineraryChangeRequest) *JsonResponse {
	/*if itineraryChangeRequest.AgencyId != m.Context.Agency.Id || itineraryChangeRequest.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}*/

	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(itineraryChangeRequest.Id)
	if securityInfo == nil || !securityInfo.Allow(m.Context.Agency.Id, m.Context.User.Id, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response, err := m.ItineraryAction.ChangeItinerary(itineraryChangeRequest)

	return &JsonResponse{
		Body:  response,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) DeleteItinerary(itineraryDeleteRequest *model.ItineraryDeleteRequest) *JsonResponse {

	response := m.ItineraryAction.DeleteItinerary(itineraryDeleteRequest)

	return &JsonResponse{
		Body: response,
	}
}

func (m *ItineraryController) DeleteItineraryTemplate(itineraryDeleteRequest *model.ItineraryDeleteRequest) *JsonResponse {
	//Endpoint disabled, as page no longer exists. Template deletion is done with /itinerary/delete instead
	response := m.ItineraryAction.DeleteItineraryTemplate(itineraryDeleteRequest)

	return &JsonResponse{
		Body: response,
	}
}

func (m *ItineraryController) CancelTransfer(request *repository.ItineraryBookingRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.CancelTransfer(request)

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) CancelItineraryBookingByAdmin(itineraryBookingRequest *repository.ItineraryBookingRequest) *repository.Itinerary {
	// check permissions

	itinerary := m.ItineraryAction.CancelItineraryBookingByAdmin(itineraryBookingRequest)

	if itinerary != nil {
		m.RestrictItineraryData(itinerary)
		m.SetTransferDetail(itinerary)
	}

	return itinerary
}

func (m *ItineraryController) HeldFailedItineraryByAdmin(heldFailedItineraryRequest *model.HeldFailedItineraryRequest) *repository.Itinerary {
	// check permissions

	itinerary := m.ItineraryAction.HoldItineraryByAdmin(heldFailedItineraryRequest)

	if itinerary != nil {
		m.RestrictItineraryData(itinerary)
	}

	return itinerary
}

func (m *ItineraryController) DeleteTransfer(request *repository.ItineraryBookingRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.DeleteTransfer(request)

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)
	m.SetAttractionDetail(itinerary)
	m.SetCarRentalDetail(itinerary)
	m.SetMultiTourDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) SendSpecialrequest(request *model.SaveSpecialRequest) *JsonResponse {
	booking := m.BookingAction.GetBooking(request.BookingId)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.BookingSpecialRequest(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *ItineraryController) SendSpecialrequestWithOption(request *model.SaveSpecialRequestWithOption) *JsonResponse {
	booking := m.BookingAction.GetBooking(request.BookingId)

	if booking == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if request.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	response := m.BookingAction.BookingSpecialRequestWithOption(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *ItineraryController) ItineraryVoucher(request *repository.ItineraryVoucherRequest) *JsonResponse {
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(request.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(m.Context.Agency.Id, m.Context.User.Id, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	coupon := m.ItineraryAction.ItineraryVoucher(request)

	return &JsonResponse{
		Body: coupon,
	}
}

func (m *ItineraryController) ItineraryVoucherForCustomer(request *model.ItineraryVoucherForCustomerRequest) *JsonResponse {
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(request.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(m.Context.Agency.Id, m.Context.User.Id, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.BookingItineraryRepository.Get(request.ItineraryId)

	if itinerary == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	coupon := m.ItineraryAction.ItineraryVoucherForCustomer(request)

	return &JsonResponse{
		Body: coupon,
	}
}

func (m *ItineraryController) ItineraryVoucherForAdmin(request *repository.ItineraryVoucherRequest) *JsonResponse {

	itinerary := m.ItineraryAction.BookingItineraryRepository.Get(request.ItineraryId)

	if itinerary == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	coupon := m.ItineraryAction.ItineraryVoucher(request)

	return &JsonResponse{
		Body: coupon,
	}
}

func (m *ItineraryController) CreateItinerary(itineraryRequest *repository.ItineraryCreationRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.CreateItinerary(itineraryRequest)

	return &JsonResponse{
		Body:  itinerary,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) CreateTransferItinerary(itineraryRequest *model.TransferItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.CreateTransferItinerary(itineraryRequest)

	return &JsonResponse{
		Body:  itinerary,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) UpdateTransferItinerary(itineraryRequest *model.TransferUpdateRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	ret := m.ItineraryAction.UpdateTransferItinerary(itineraryRequest)

	return &JsonResponse{
		Body: ret,
	}
}

func (m *ItineraryController) UpdateAttractionItinerary(itineraryRequest *model.AttractionUpdateRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	ret := m.ItineraryAction.UpdateAttractionItinerary(itineraryRequest)

	return &JsonResponse{
		Body: ret,
	}
}
func (m *ItineraryController) UpdateMultitourItinerary(itineraryRequest *model.MultitourUpdateRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	ret := m.ItineraryAction.UpdateMultitourItinerary(itineraryRequest)

	return &JsonResponse{
		Body: ret,
	}
}

func (m *ItineraryController) DeleteItineraryTransfer(itineraryRequest *repository.ItineraryBookingRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary, err := m.ItineraryAction.DeleteItineraryTransfer(itineraryRequest)

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)

	return &JsonResponse{
		Body:  itinerary,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) CreateItineraryHold(itineraryRequest *repository.ItineraryCreationRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.CreateItineraryHold(itineraryRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}

}

func (m *ItineraryController) ExecuteBookingConfirm(bookingRequest *model.BookingConfirmationRequest) *JsonResponse {

	if bookingRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.ExecuteBookingConfirm(bookingRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}
}

func (m *ItineraryController) CreateItineraryDefer(itineraryRequest *repository.ItineraryCreationRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if !m.Context.Agency.SettingsCheckDeferred() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.CreateItineraryDefer(itineraryRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}

}

func (m *ItineraryController) CreateItineraryTransferHold(transferHoldRequest *model.TransferHoldRequest) *JsonResponse {

	if transferHoldRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itineraryConfirmation := m.ItineraryAction.CreateTransferHold(transferHoldRequest)

	return &JsonResponse{
		Body: itineraryConfirmation,
	}

}

func (m *ItineraryController) GetItinerary(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(itineraryRequest.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(itineraryRequest.AgencyId, itineraryRequest.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.GetItinerary(itineraryRequest.ItineraryId)

	if itinerary == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)
	m.SetAttractionDetail(itinerary)
	m.SetCarRentalDetail(itinerary)
	m.SetMultiTourDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) GetItineraryDefaultQuota(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(itineraryRequest.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(itineraryRequest.AgencyId, itineraryRequest.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	ret := m.ItineraryAction.GetItineraryDefaultQuota(itineraryRequest)

	return &JsonResponse{
		Body: ret,
	}
}

func (m *ItineraryController) GetItinerarySimple(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(itineraryRequest.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(itineraryRequest.AgencyId, itineraryRequest.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.GetItinerary(itineraryRequest.ItineraryId)

	if itinerary == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	m.RestrictItineraryData(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) GetConfirmedItinerary(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(itineraryRequest.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(itineraryRequest.AgencyId, itineraryRequest.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.GetConfirmedItinerary(itineraryRequest.ItineraryId)

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) GetItineraryForClone(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
	securityInfo := m.SecurityAction.GetItinerarySecurityInfo(itineraryRequest.ItineraryId)
	if securityInfo == nil || !securityInfo.Allow(itineraryRequest.AgencyId, itineraryRequest.UserId, m.Context.Profile.Id) {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	itinerary := m.ItineraryAction.GetItineraryForClone(itineraryRequest.ItineraryId)

	m.RestrictItineraryData(&itinerary.Itinerary)
	m.SetTransferDetail(&itinerary.Itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) CloneItinerary(itineraryRequest *model.ItineraryCloneRequest) *JsonResponse {

	itinerary, _ := m.ItineraryAction.CloneItinerary(itineraryRequest)
	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}
}

func (m *ItineraryController) RefreshItinerary(itineraryRequest *repository.ItineraryRequest) *JsonResponse {

	if itineraryRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	err := m.ItineraryAction.RefreshItinerary(itineraryRequest)

	if err != nil {
		return &JsonResponse{
			Body:  nil,
			Error: &JsonResponseError{Message: err.Error()},
		}
	}

	itinerary := m.ItineraryAction.GetItinerary(itineraryRequest.ItineraryId)

	m.RestrictItineraryData(itinerary)
	m.SetTransferDetail(itinerary)
	m.SetAttractionDetail(itinerary)
	m.SetCarRentalDetail(itinerary)
	m.SetMultiTourDetail(itinerary)

	return &JsonResponse{
		Body: itinerary,
	}

}

func (m *ItineraryController) SaveItinerary(itinerary *repository.Itinerary) (*repository.Itinerary, error) {

	// validate user
	// check permissions

	return m.ItineraryAction.SaveItinerary(itinerary)
}

func (m *ItineraryController) GetSupplierBookingInfo(bookingId int) *models.BookingInfoResponse {

	booking := m.BookingAction.GetBooking(bookingId)
	//fmt.Println("booking", booking)
	return m.ItineraryAction.GetBookingInfo(booking)
}

func (m *ItineraryController) FindSupplierBookingInfo(bookingId int) *models.BookingInfoResponse {

	booking := m.BookingAction.GetBooking(bookingId)
	fmt.Println("booking", booking)
	return m.ItineraryAction.FindBookingInfo(booking)
}

/*
func (m *ItineraryController) ListItineraries(itineraryFilterRequest *repository.ItineraryFilterRequest) *JsonResponse {

	// validate user
	// check permissions

	return &JsonResponse{
		Body: m.ItineraryAction.ListItineraries(itineraryFilterRequest),
	}
}
*/
