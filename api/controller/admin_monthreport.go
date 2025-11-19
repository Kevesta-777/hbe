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

type AdminMonthReportController struct {
	Context            echo.Context
	ReportSystemAction *roomres_action.ReportSystemAction
}

func NewMonthReportController(context echo.Context, rrContext *rrcontext.Context) *AdminMonthReportController {
	return &AdminMonthReportController{
		Context:            context,
		ReportSystemAction: roomres_action.NewReportSystemAction(rrContext),
	}
}

func (m *AdminMonthReportController) GetReportMonths() error {
	result := m.ReportSystemAction.GetReportMonths()

	return m.Context.JSON(http.StatusOK, result)
}

func (m *AdminMonthReportController) SearchMonthReport() error {
	searchItem := &model.MonthReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	result := m.ReportSystemAction.SearchMonthReport(searchItem)

	return m.Context.JSON(http.StatusOK, result)
}

func (m *AdminMonthReportController) ExportMonthReportCSV() error {
	searchItem := &model.MonthReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}
	writer := m.Context.Response().Writer
	writer.WriteHeader(http.StatusOK)
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Disposition", "attachment; filename=month-report.csv")

	result := m.ReportSystemAction.SearchMonthReportFull(searchItem)

	w := csv.NewWriter(m.Context.Response().Writer)
	defer w.Flush()

	w.Write([]string{
		"Provider",
		// "Report Type",
		// "Month",
		// "Profile",
		"Num of Bookings",
		"Room Nights",
		"Our Cost",
		"RR Revenue",
		"OTA Commission",
		"Agent Commission",
		"RR Commission",
		"RR Profit",
		"Points Earned",
	})

	for _, record := range result {
		row := []string{
			record.Provider,
			// record.ReportType,
			// record.Month,
			// record.Profile,
			fmt.Sprintf("%d", record.NumBookings),
			fmt.Sprintf("%d", record.NumRoomnights),
			fmt.Sprintf("$%.02f", record.NetCost),
			fmt.Sprintf("$%.02f", record.RrRevenue),
			fmt.Sprintf("$%.02f", record.OtaCommission),
			fmt.Sprintf("$%.02f", record.AgentCommission),
			fmt.Sprintf("$%.02f", record.RrCommission),
			fmt.Sprintf("$%.02f", record.RrProfit),
			fmt.Sprintf("$%.02f", record.PointsEarned),
		}
		if err := w.Write(row); err != nil {
			fmt.Println(err)
		}
	}

	return nil
}
