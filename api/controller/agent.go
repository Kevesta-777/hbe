package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AgentController struct {
	Context    echo.Context
	Controller *rrcontroller.AgentController
}

func NewAgentController(context echo.Context, rrContext *rrcontext.Context) *AgentController {
	return &AgentController{
		Context:    context,
		Controller: rrcontroller.NewAgentController(rrContext),
	}
}

func (m *AgentController) GetAgent() error {

	req := &rrmodel.AgentSearchRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgent(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgentController) UpdateAgent() error {

	req := &rrmodel.PermissionRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.UpdateAgent(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}