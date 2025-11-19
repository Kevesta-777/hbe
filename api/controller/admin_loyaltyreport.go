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

type AdminLoyaltyReportController struct {
	Context             echo.Context
	LoyaltyReportAction *roomres_action.LoyaltyReportAction
}

func NewLoyaltyReportController(context echo.Context, rrContext *rrcontext.Context) *AdminLoyaltyReportController {
	return &AdminLoyaltyReportController{
		Context:             context,
		LoyaltyReportAction: roomres_action.NewLoyaltyReportAction(rrContext),
	}
}

func (m *AdminLoyaltyReportController) SearchLoyaltyReport() error {
	searchItem := &model.LoyaltyReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	result, _ := m.LoyaltyReportAction.SearchReport(searchItem)

	return m.Context.JSON(http.StatusOK, result)
}

func (m *AdminLoyaltyReportController) ExportLoyaltyReportCSV() error {
	searchItem := &model.LoyaltyReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}
	writer := m.Context.Response().Writer
	writer.WriteHeader(http.StatusOK)
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Disposition", "attachment; filename=month-report.csv")

	result, _ := m.LoyaltyReportAction.SearchReport(searchItem)

	w := csv.NewWriter(m.Context.Response().Writer)
	defer w.Flush()

	w.Write([]string{
		"Profile",
		"Points become pending",
		"Points become live in the month",
		"Points earned in the month from bookings",
		"Points into live in the month",
		"Points used for future check-in",
		"Points used for check-in within the same month",
		"Points used for bookings that have checked-in in the given month",
		"Total outstanding balance of earned points(Live)",
		"Total outstanding balance of earned points(Pending)",
		"Total outstanding balance of earned points",
		"Total outstanding balance of marketing points",
		"Total points that have been spent but are for future check-in",
		"Total points that have ever been spent and have already checked-in",
	})

	for _, record := range result {
		row := []string{
			record.Profile,
			fmt.Sprintf("%.02f", record.PointsPending),
			fmt.Sprintf("%.02f", record.PointsEarnedCurrent),
			fmt.Sprintf("%.02f", record.PointsEarnedCurrentAll),
			fmt.Sprintf("%.02f", record.PointLiveCurrent),
			fmt.Sprintf("%.02f", record.PointUsedFutureCheckin),
			fmt.Sprintf("%.02f", record.PointCurrentUsedCurrentCheckin),
			fmt.Sprintf("%.02f", record.PointUsedCurrentCheckin),
			fmt.Sprintf("%.02f", record.PointTotalBalanceLive),
			fmt.Sprintf("%.02f", record.PointTotalBalancePending),
			fmt.Sprintf("%.02f", record.PointTotalBalanceAll),
			fmt.Sprintf("%.02f", record.PointTotalMarketing),
			fmt.Sprintf("%.02f", record.PointTotalUsedFuture),
			fmt.Sprintf("%.02f", record.PointTotalUsedPast),
		}
		if err := w.Write(row); err != nil {
			fmt.Println(err)
		}
	}

	return nil
}
