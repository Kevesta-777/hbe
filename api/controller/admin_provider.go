package controller

import (
	"net/http"
	"strconv"

	outeraction "roomres/action"
	"roomres/api/action"
	outermodel "roomres/model"
	"roomres/rrcontext"

	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminProviderController struct {
	Context             echo.Context
	RRContext           *rrcontext.Context
	ProviderAction      *action.ProviderAction
	OuterProviderAction *outeraction.ProviderAction
}

func NewProviderController(context echo.Context, rrContext *rrcontext.Context) *AdminProviderController {
	return &AdminProviderController{
		Context:             context,
		ProviderAction:      action.NewProviderAction(context),
		OuterProviderAction: outeraction.NewProviderAction(rrContext),
	}
}

func (m *AdminProviderController) GetProviders() error {
	query := m.Context.QueryParam("query")
	providers, err := m.ProviderAction.GetProviders(query)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Providers do not exist.")
	}
	return m.Context.JSON(http.StatusOK, providers)
}

func (m *AdminProviderController) GetProvider() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Provider Id must be int")
	}

	provider, err := m.ProviderAction.GetProvider(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Provider does not exist.")
	}

	return m.Context.JSON(http.StatusOK, provider)
}

func (m *AdminProviderController) CreateProvider() error {
	provider := &Provider{}
	if err := m.Context.Bind(provider); err != nil {
		return err
	}

	if err := m.ProviderAction.CreateProvider(provider); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Provider can not Create.")
	}

	return m.Context.JSON(http.StatusOK, provider)
}

func (m *AdminProviderController) UpdateProvider() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Provider Id must be int")
	}

	provider := &Provider{Id: id}
	if err := m.Context.Bind(provider); err != nil {
		return err
	}

	if err := m.ProviderAction.UpdateProvider(provider); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Provider can not update.")
	}

	return m.Context.JSON(http.StatusOK, provider)
}

func (m *AdminProviderController) UpdateStatusProvider() error {

	updateRequest := &outermodel.UpdateProviderStatusRequest{}
	if err := m.Context.Bind(updateRequest); err != nil {
		return err
	}

	result := m.OuterProviderAction.UpdateStatusProvider(updateRequest)
	if result == false {
		return echo.NewHTTPError(http.StatusInternalServerError, "Provider can not update.")
	}

	return m.Context.JSON(http.StatusOK, result)
}

func (m *AdminProviderController) DeleteProvider() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Provider Id must be int")
	}

	if err := m.ProviderAction.DeleteProvider(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Provider can not delete.")
	}

	return m.Context.JSON(http.StatusOK, nil)
}
