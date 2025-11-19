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

type AdminExpediaCheckInReportController struct {
	Context                    echo.Context
	ExpediaCheckInReportAction *roomres_action.ExpediaCheckInReportAction
}

func NewExpediaCheckInReportController(context echo.Context, rrContext *rrcontext.Context) *AdminExpediaCheckInReportController {
	return &AdminExpediaCheckInReportController{
		Context:                    context,
		ExpediaCheckInReportAction: roomres_action.NewExpediaCheckInReportAction(rrContext),
	}
}

func (m *AdminExpediaCheckInReportController) SearchExpediaCheckInReport() error {
	searchItem := &model.ExpediaCheckInReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	result, _ := m.ExpediaCheckInReportAction.SearchReport(searchItem)

	return m.Context.JSON(http.StatusOK, result)
}

func (m *AdminExpediaCheckInReportController) ExportExpediaCheckInReportCSV() error {
	searchItem := &model.ExpediaCheckInReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}
	writer := m.Context.Response().Writer
	writer.WriteHeader(http.StatusOK)
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Disposition", "attachment; filename=month-report.csv")

	result, _ := m.ExpediaCheckInReportAction.SearchReport(searchItem)

	w := csv.NewWriter(m.Context.Response().Writer)
	defer w.Flush()

	w.Write([]string{
		"Supplier Name",
		"Profile",
		"Num of Bookings",
		"Revenue",
		"Cost",
		"Commission (EAN)",
		"Agent Commission",
	})

	for _, record := range result {
		row := []string{
			record.Provider,
			record.Profile,
			fmt.Sprintf("%d", record.NumBookings),
			fmt.Sprintf("$%.02f", record.NetCost),
			fmt.Sprintf("$%.02f", record.RrRevenue),
			fmt.Sprintf("$%.02f", record.OtaCommission),
			fmt.Sprintf("$%.02f", record.AgentCommission),
		}
		if err := w.Write(row); err != nil {
			fmt.Println(err)
		}
	}

	return nil
}
