package controller

import (
	"encoding/csv"
	"fmt"
	"net/http"

	roomres_action "roomres/action"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminFutureReportController struct {
	Context            echo.Context
	FutureReportAction *roomres_action.FutureReportAction
}

func NewFutureReportController(context echo.Context, rrContext *rrcontext.Context) *AdminFutureReportController {
	return &AdminFutureReportController{
		Context:            context,
		FutureReportAction: roomres_action.NewFutureReportAction(rrContext),
	}
}

func (m *AdminFutureReportController) SearchFutureReport() error {
	searchItem := &model.FutureReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	result, _ := m.FutureReportAction.SearchReport(searchItem)

	return m.Context.JSON(http.StatusOK, result)
}

func (m *AdminFutureReportController) ExportFutureReportCSV() error {
	searchItem := &model.FutureReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}
	writer := m.Context.Response().Writer
	writer.WriteHeader(http.StatusOK)
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Disposition", "attachment; filename=month-report.csv")

	result, _ := m.FutureReportAction.SearchReport(searchItem)

	w := csv.NewWriter(m.Context.Response().Writer)
	defer w.Flush()

	w.Write([]string{
		"Supplier Name",
		// "Profile",
		"Num of Bookings",
		"Revenue",
		"Cost",
		"Commission (EAN)",
		"Agent Commission",
		"Profit",
	})

	for _, record := range result {
		row := []string{
			record.Provider,
			// record.Profile,
			fmt.Sprintf("%d", record.NumBookings),
			fmt.Sprintf("$%.02f", record.NetCost),
			fmt.Sprintf("$%.02f", record.RrRevenue),
			fmt.Sprintf("$%.02f", record.OtaCommission),
			fmt.Sprintf("$%.02f", record.AgentCommission),
			fmt.Sprintf("$%.02f", record.Profit),
		}
		if err := w.Write(row); err != nil {
			fmt.Println(err)
		}
	}

	return nil
}
