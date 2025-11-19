package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type TransferController struct {
	Context    echo.Context
	Controller *rrcontroller.TransferController
}

func NewTransferController(context echo.Context, rrContext *rrcontext.Context) *TransferController {
	return &TransferController{
		Context:    context,
		Controller: rrcontroller.NewTransferController(rrContext),
	}
}

func (m *TransferController) SearchTransfer() error {

	request := &model.TransferSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchTransfer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
func (m *TransferController) GetBooking() error {

	request := &model.TransferSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchTransfer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) CancelBooking() error {

	request := &model.TransferBookingCancelRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CancelBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) CancelBookingInternal() error {

	request := &model.TransferBookingCancelRequestInternal{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CancelBookingInternal(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) UpdateBooking() error {

	request := &model.TransferSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchTransfer(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) SearchDestinations() error {

	request := &model.TransferDestinationSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchTransferDestinations(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) GetAllRoutes() error {

	request := &model.GetAllRoutesRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetAllRoutes(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) GetAllCountries() error {
	response := m.Controller.GetAllCountries()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) GetAirportsByCountry() error {

	request := &model.GetAirportsByCountryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetAirportsByCountry(request.CountryCode)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) GetAirport() error {

	request := &model.GetAirportByAirportCodeRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetAirport(request.AirportCode)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) GetPickupLocations() error {

	request := &model.GetLocationRequest2{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetPickupLocations2(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) GetDropoffLocations() error {

	request := &model.GetLocationRequest2{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetDropoffLocations2(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *TransferController) MakeCoupon() error {

	request := &model.TransferCouponRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.MakeCoupon(request)

	return m.Context.String(http.StatusOK, (string(response.Body.(*model.Coupon).Body)))
}

func (m *TransferController) MakeTransferCouponForAdmin() error {
	request := &model.TransferCouponRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.MakeTransferCouponForAdmin(request)

	return m.Context.String(http.StatusOK, (string(response.Body.(*model.Coupon).Body)))
}

func (m *TransferController) ResendTransferConfirm() error {
	request := &model.TransferConfirmRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ResendTransferConfirm(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
