package controller

import (
	"net/http"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminAffiliateController struct {
	Context         echo.Context
	AffiliateAction *action.AffiliateAction
}

func NewAffiliateController(context echo.Context) *AdminAffiliateController {
	return &AdminAffiliateController{
		Context:         context,
		AffiliateAction: action.NewAffiliateAction(context),
	}
}

func (m *AdminAffiliateController) GetAffiliates() error {
	affiliates := []*Affiliate{}

	affiliates, totalCount, err := m.AffiliateAction.GetAffiliates()

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Affiliates do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &AffiliatePage{
		Total:         totalCount,
		AffiliateList: affiliates,
	})
}
