package controller

import (
	"net/http"

	roomres_action "roomres/action"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AdminTierReportController struct {
	Context          echo.Context
	TierReportAction *roomres_action.TierReportAction
}

func NewTierReportController(context echo.Context, rrContext *rrcontext.Context) *AdminTierReportController {
	return &AdminTierReportController{
		Context:          context,
		TierReportAction: roomres_action.NewTierReportAction(rrContext),
	}
}

func (m *AdminTierReportController) SearchTierReport() error {
	searchItem := &model.TierReportSearch{}
	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	result, _ := m.TierReportAction.SearchReport(searchItem)

	return m.Context.JSON(http.StatusOK, result)
}

func (m *AdminTierReportController) ExportTierReportCSV() error {

	return nil
}
