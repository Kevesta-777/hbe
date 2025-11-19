package controller

import (
	"net/http"

	"roomres/api/action"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminSupplierController struct {
	Context        echo.Context
	SupplierAction *action.SupplierAction
}

func NewSupplierController(context echo.Context) *AdminSupplierController {
	return &AdminSupplierController{
		Context:        context,
		SupplierAction: action.NewSupplierAction(context),
	}
}

func (m *AdminSupplierController) GetSuppliers() error {
	affiliates := []*Supplier{}

	affiliates, totalCount, err := m.SupplierAction.GetSuppliers()

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Suppliers do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &SupplierPage{
		Total:        totalCount,
		SupplierList: affiliates,
	})
}
