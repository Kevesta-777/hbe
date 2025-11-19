package controller

import (
	"net/http"
	"strconv"

	rrcontroller "roomres/controller"
	"roomres/model"
	rrmodel "roomres/model"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type BookingController struct {
	Context    echo.Context
	Controller *rrcontroller.BookingController
}

func NewBookingController(context echo.Context, rrContext *rrcontext.Context) *BookingController {
	return &BookingController{
		Context:    context,
		Controller: rrcontroller.NewBookingController(rrContext),
	}
}

func (m *BookingController) GenerateBookingReport() error {

	request := &rrmodel.BookingReportRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GenerateBookingReport(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *BookingController) GenerateBookingReportDownload() error {

	req := &rrmodel.BookingReportRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GenerateBookingReportDownload(req)

	return m.Context.String(http.StatusOK, (string(response.Body.(*model.BookingReportDownloadResponse).Body)))
}

func (m *BookingController) ChangeBooking() error {

	request := &rrmodel.BookingChangeRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ChangeBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *BookingController) AgentBookingCancelRequest() error {

	request := &rrmodel.BookingCancelRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.AgentBookingCancelRequest(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *BookingController) ResendBookingConfirm() error {

	request := &repository.BookingConfirmRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ResendBookingConfirm(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *BookingController) PreviewConfirmEmail() error {

	request := &repository.BookingConfirmRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.PreviewConfirmEmail(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *BookingController) SavePdfConfirmEmail() error {

	request := &repository.BookingConfirmRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SavePdfConfirmEmail(request)

	return m.Context.String(http.StatusOK, (string(response.Body.(*model.Coupon).Body)))
}

func (m *BookingController) SendEmailofHCN() error {

	request := &model.SendEmailofHCNRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendEmailofHCN(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *BookingController) MakeBookingCouponForAdmin() error {
	request := &model.BookingCouponRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.MakeBookingCouponForAdmin(request)

	return m.Context.String(http.StatusOK, (string(response.Body.(*model.Coupon).Body)))
}

func (m *BookingController) HotelBookingCancel() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	bookingRes := m.Controller.HotelBookingCancel(id)

	return m.Context.JSON(http.StatusOK, bookingRes.Body)
}

func (m *BookingController) ClickToCapture() error {
	request := &model.BookingClickToCaptureRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ClickToCapture(request)

	return m.Context.JSON(http.StatusOK, response.Body)
}
