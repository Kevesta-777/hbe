package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type SupplierStatementController struct {
	Context    echo.Context
	Controller *rrcontroller.SupplierStatementController
}

func NewSupplierStatementController(context echo.Context, rrContext *rrcontext.Context) *SupplierStatementController {
	return &SupplierStatementController{
		Context:    context,
		Controller: rrcontroller.NewSupplierStatementController(rrContext),
	}
}

func (m *SupplierStatementController) GetSupplierStatements() error {
	searchItem := &rrmodel.SupplierStatementSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetSupplierStatements(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierStatementController) GetSupplierStatement() error {
	request := &rrmodel.SupplierStatement{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetSupplierStatement(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierStatementController) CreateSupplierStatement() error {
	request := &rrmodel.SupplierStatement{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateSupplierStatement(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierStatementController) UpdateSupplierStatement() error {
	request := &rrmodel.SupplierStatement{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateSupplierStatement(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
