package controller

import (
	"net/http"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminStripeReportController struct {
	Context            echo.Context
	StripeReportAction *action.StripeReportAction
}

func NewAdminStripeReportController(context echo.Context) *AdminStripeReportController {
	return &AdminStripeReportController{
		Context:            context,
		StripeReportAction: action.NewStripeReportAction(context),
	}
}

func (m *AdminStripeReportController) GetMatches() error {
	bookings := []*StripeReport{}
	searchItem := &StripeReportSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.StripeReportAction.GetMatches(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "StripeReports do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &StripeReportPage{
		Total:    totalCount,
		Offset:   searchItem.Offset,
		PageSize: searchItem.Limit,
		List:     bookings,
	})
}

func (m *AdminStripeReportController) GetRROnly() error {
	bookings := []*StripeReport{}
	searchItem := &StripeReportSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.StripeReportAction.GetRROnly(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "StripeReports do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &StripeReportPage{
		Total:    totalCount,
		Offset:   searchItem.Offset,
		PageSize: searchItem.Limit,
		List:     bookings,
	})
}

func (m *AdminStripeReportController) GetStripeOnly() error {
	bookings := []*StripeReport{}
	searchItem := &StripeReportSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.StripeReportAction.GetStripeOnly(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "StripeReports do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &StripeReportPage{
		Total:    totalCount,
		Offset:   searchItem.Offset,
		PageSize: searchItem.Limit,
		List:     bookings,
	})
}
