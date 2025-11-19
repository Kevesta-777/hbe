package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type ItineraryController struct {
	Context    echo.Context
	Controller *rrcontroller.ItineraryController
}

func NewItineraryController(context echo.Context, rrContext *rrcontext.Context) *ItineraryController {
	return &ItineraryController{
		Context:    context,
		Controller: rrcontroller.NewItineraryController(rrContext),
	}
}

func (m *ItineraryController) CreateItinerary() error {

	request := &repository.ItineraryCreationRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CreateTransferItinerary() error {

	request := &rrmodel.TransferItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.CreateTransferItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) UpdateTransferItinerary() error {

	request := &rrmodel.TransferUpdateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateTransferItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) UpdateAttractionItinerary() error {

	request := &rrmodel.AttractionUpdateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateAttractionItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) UpdateMultitourItinerary() error {

	request := &rrmodel.MultitourUpdateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateMultitourItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeleteItineraryTransfer() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteItineraryTransfer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

//CreateTransferItinerary

func (m *ItineraryController) FinalizeItineraryHold() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.FinalizeItineraryHold(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CreateItineraryHold() error {

	request := &repository.ItineraryCreationRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateItineraryHold(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) BookingConfirm() error {

	request := &rrmodel.BookingConfirmationRequest{}
	if err := m.Context.Bind(request); err != nil {
		fmt.Println("Error", err)
		return err
	}

	response := m.Controller.ExecuteBookingConfirm(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CreateItineraryDefer() error {

	request := &repository.ItineraryCreationRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateItineraryDefer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CreateItineraryTransferHold() error {

	request := &rrmodel.TransferHoldRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateItineraryTransferHold(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) AddBookingToItinerary() error {

	request := &repository.ItineraryCreationRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.AddBookingToItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *ItineraryController) AddTransferBookingToItinerary() error {

	request := &rrmodel.TransferItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.AddTransferBookingToItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *ItineraryController) AddBookingHoldToItinerary() error {

	request := &repository.ItineraryCreationRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.AddBookingHoldToItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) RefreshItinerary() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.RefreshItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetItinerary() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetItineraryDefaultQuota() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetItineraryDefaultQuota(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetItinerarySimple() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetItinerarySimple(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetConfirmedItinerary() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetConfirmedItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetItineraryForClone() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetItineraryForClone(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CloneItinerary() error {

	request := &rrmodel.ItineraryCloneRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CloneItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeleteItineraryBooking() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteItineraryBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CancelItineraryBooking() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CancelItineraryBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ConfirmItinerary() error {

	//fmt.Printf("confirmation requested \n")

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {

		//bodyBytes, _ := ioutil.ReadAll(m.Context.Request().Body)

		//fmt.Printf("binding request  %s \n", err.Error())
		//fmt.Printf("binding request  %s \n", string(bodyBytes))

		return err
	}

	response := m.Controller.ConfirmItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ConfirmSingleBooking() error {

	//fmt.Printf("confirmation requested \n")

	request := &repository.ConfirmSingleBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ConfirmSingleBookingByAdmin(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ConfirmSingleTransfer() error {

	//fmt.Printf("confirmation requested \n")

	request := &repository.ConfirmSingleBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ConfirmSingleTransfer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) HoldItinerary() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.HoldItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeferItinerary() error {

	request := &repository.ItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.DeferItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) SearchItineraries() error {

	request := &rrmodel.ItinerarySearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchItineraries(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) SearchItinerariesTemplates() error {

	request := &rrmodel.ItineraryTemplateSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchItinerariesTemplates(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ChangeItinerary() error {

	request := &rrmodel.ItineraryChangeRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ChangeItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeleteItinerary() error {

	request := &rrmodel.ItineraryDeleteRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeleteItineraryTemplate() error {
	//Endpoint disabled, as page no longer exists. Template deletion is done with /itinerary/delete instead
	request := &rrmodel.ItineraryDeleteRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteItineraryTemplate(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CancelTransfer() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CancelTransfer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeleteTransfer() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteTransfer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) SendSpecialrequest() error {
	request := &rrmodel.SaveSpecialRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendSpecialrequest(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) SendSpecialrequestWithOption() error {
	request := &rrmodel.SaveSpecialRequestWithOption{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendSpecialrequestWithOption(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ItineraryVoucher() error {

	request := &repository.ItineraryVoucherRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryVoucher(request)

	return m.Context.String(http.StatusOK, (string(response.Body.(*rrmodel.Coupon).Body)))
}

func (m *ItineraryController) ItineraryVoucherForCustomer() error {

	request := &rrmodel.ItineraryVoucherForCustomerRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryVoucherForCustomer(request)

	return m.Context.String(http.StatusOK, (string(response.Body.(*rrmodel.Coupon).Body)))
}

func (m *ItineraryController) ItineraryVoucherForAdmin() error {

	request := &repository.ItineraryVoucherRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryVoucherForAdmin(request)

	return m.Context.String(http.StatusOK, (string(response.Body.(*rrmodel.Coupon).Body)))
}

type AdminTestController struct {
	Context    echo.Context
	Controller *rrcontroller.ItineraryController
}

func NewAbcController(context echo.Context, rrContext *rrcontext.Context) *AdminTestController {
	return &AdminTestController{
		Context:    context,
		Controller: rrcontroller.NewItineraryController(rrContext),
	}
}

func (m *AdminTestController) Test1() error {
	return m.Context.JSON(http.StatusOK, "OK")
}
