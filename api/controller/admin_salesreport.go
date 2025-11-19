package controller

import (
	"fmt"
	"net/http"

	roomres_action "roomres/action"
	roomres_repository "roomres/repository"
	"roomres/rrcontext"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminSalesReportController struct {
	Context           echo.Context
	SalesReportAction *action.SalesReportAction
	ExcelReportAction *roomres_action.ExcelReportAction
}

func NewSalesReportController(context echo.Context, rrContext *rrcontext.Context) *AdminSalesReportController {
	return &AdminSalesReportController{
		Context:           context,
		SalesReportAction: action.NewSalesReportAction(context),
		ExcelReportAction: roomres_action.NewExcelReportAction(rrContext),
	}
}

func (m *AdminSalesReportController) GetSalesReports() error {
	salesReports := []*SalesReport{}
	searchItem := &SalesReportSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	salesReports, totalCount, err := m.SalesReportAction.GetSalesReports(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "SalesReports do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &SalesReportPage{
		Total:           totalCount,
		Offset:          searchItem.Offset,
		PageSize:        searchItem.Limit,
		SalesReportList: salesReports,
	})
}

func (m *AdminSalesReportController) GetHotelSalesReports() error {
	salesReports := &HotelSalesReportResponse{}
	searchItem := &HotelSalesReportSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	salesReports, err := m.SalesReportAction.GetHotelSalesReports(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "HotelSalesReports do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &HotelSalesReportPage{
		Total:            searchItem.Limit,
		Offset:           searchItem.Offset,
		PageSize:         searchItem.Limit,
		HotelSalesReport: salesReports,
	})
}

func (m *AdminSalesReportController) GetBookingsByConditions() error {
	numBookings := &BookingsByConditions{}

	numBookings = m.SalesReportAction.GetBookingsByConditions()

	return m.Context.JSON(http.StatusOK, numBookings)
}

func (m *AdminSalesReportController) GetDailySalesReport() error {
	numBookings := &DailySalesReport{}

	numBookings = m.SalesReportAction.GetDailySalesReport()

	return m.Context.JSON(http.StatusOK, numBookings)
}

func (m *AdminSalesReportController) DownloadSalesReport() error {
	name := m.Context.Param("name")

	searchItem := &roomres_repository.SalesReportRequest{}
	if err := m.Context.Bind(searchItem); err != nil {
		fmt.Println("Error", err)
		return err
	}

	err, content := m.ExcelReportAction.CreateSalesReport(name, searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}
