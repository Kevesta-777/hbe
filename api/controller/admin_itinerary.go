package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"strconv"
	"time"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminItineraryController struct {
	Context    echo.Context
	Controller *rrcontroller.ItineraryController

	ItineraryAction *action.ItineraryAction
}

func NewAdminItineraryController(context echo.Context, rrContext *rrcontext.Context) *AdminItineraryController {
	return &AdminItineraryController{
		Context:         context,
		Controller:      rrcontroller.NewItineraryController(rrContext),
		ItineraryAction: action.NewItineraryAction(context),
	}
}

func (m *AdminItineraryController) UpdateHoldDate() error {
	holdDateInfo := &HoldDateInfo{}
	var newholdDate time.Time
	var err error

	if err = m.Context.Bind(holdDateInfo); err != nil {
		return err
	}

	if newholdDate, err = m.ItineraryAction.UpdateHoldDate(holdDateInfo); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Itinerary hold time can not update.")
	}

	return m.Context.JSON(http.StatusOK, newholdDate)
}

func (m *AdminItineraryController) HeldFailedItinerary() error {
	heldFailedItineraryRequest := &model.HeldFailedItineraryRequest{}
	if err := m.Context.Bind(heldFailedItineraryRequest); err != nil {
		return err
	}

	itinerary := m.Controller.HeldFailedItineraryByAdmin(heldFailedItineraryRequest)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) FetchItineraryList() error {
	searchRequest := &model.ItineraryReportSearch{}
	if err := m.Context.Bind(searchRequest); err != nil {
		return err
	}

	itinerary := m.Controller.GetPageList(searchRequest)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) GetItinerary() error {
	request := &model.ItineraryReportDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	itinerary := m.Controller.GetItineraryReportDetail(request)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) EnableTemplateAccessType() error {
	request := &model.ItineraryReportDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	itinerary := m.Controller.EnableTemplateAccessType(request)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) DisableTemplateAccessType() error {
	request := &model.ItineraryReportDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	itinerary := m.Controller.DisableTemplateAccessType(request)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) SetTemplateAccess() error {
	request := &model.SetTemplateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	itinerary := m.Controller.SetTemplateAccess(request)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) StartItineraryRange() error {
	request := &model.ItineraryRangeRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	itinerary := m.Controller.StartItineraryRange(request)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) StopItineraryRange() error {
	request := &model.ItineraryRangeRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	itinerary := m.Controller.StopItineraryRange(request)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) CancelBooking() error {
	cancelRequest := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(cancelRequest); err != nil {
		return err
	}

	itinerary := m.Controller.CancelItineraryBookingByAdmin(cancelRequest)

	return m.Context.JSON(http.StatusOK, itinerary)
}

func (m *AdminItineraryController) GetSupplierBookingInfo() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	bookingInfo := m.Controller.GetSupplierBookingInfo(id)

	return m.Context.JSON(http.StatusOK, bookingInfo)
}

func (m *AdminItineraryController) FindSupplierBookingInfo() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	bookingInfo := m.Controller.FindSupplierBookingInfo(id)

	return m.Context.JSON(http.StatusOK, bookingInfo)
}
