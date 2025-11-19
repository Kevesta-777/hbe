package controller

import (
	"fmt"
	"net/http"
	roomres_action "roomres/action"
	"roomres/repository"

	"roomres/rrcontext"
	"strconv"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminSupplierBookingController struct {
	Context               echo.Context
	SupplierBookingAction *action.SupplierBookingAction
	ExcelReportAction     *roomres_action.ExcelReportAction
}

func NewAdminSupplierBookingController(context echo.Context, rrContext *rrcontext.Context) *AdminSupplierBookingController {
	return &AdminSupplierBookingController{
		Context:               context,
		SupplierBookingAction: action.NewSupplierBookingAction(context),
		ExcelReportAction:     roomres_action.NewExcelReportAction(rrContext),
	}
}

func (m *AdminSupplierBookingController) GetMatchesWithBooking() error {
	bookings := []*SupplierBooking{}
	searchItem := &SupplierBookingSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.SupplierBookingAction.GetMatchesWithBooking(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "SupplierBookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &SupplierBookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}

func (m *AdminSupplierBookingController) GetMatchWithBooking() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Booking Id must be int")
	}

	booking, err := m.SupplierBookingAction.GetMatchWithBooking(id)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "SupplierBooking does not exist.")
	}

	return m.Context.JSON(http.StatusOK, booking)
}

func (m *AdminSupplierBookingController) UpdateMatchWithBooking() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "SupplierBooking Id must be int")
	}

	booking := &repository.SupplierBooking{Id: id}
	if err := m.Context.Bind(booking); err != nil {
		return err
	}

	if err := m.SupplierBookingAction.UpdateMatchWithBooking(booking); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "SupplierBooking can not update.")
	}

	return m.Context.JSON(http.StatusOK, booking)
}

func (m *AdminSupplierBookingController) DownloadSupplierMatchReport() error {
	name := m.Context.Param("name")

	searchItem := &repository.SupplierMatchReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content := m.ExcelReportAction.CreateSupplierMatchReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}
