package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type AgentExtendProfileController struct {
	Context    echo.Context
	Controller *rrcontroller.AgentExtendProfileController
}

func NewAgentExtendProfileController(context echo.Context, rrContext *rrcontext.Context) *AgentExtendProfileController {
	return &AgentExtendProfileController{
		Context:    context,
		Controller: rrcontroller.NewAgentExtendProfileController(rrContext),
	}
}

func (m *AgentExtendProfileController) AddAgentExtendProfile() error {

	req := &rrmodel.UserProfileExtend{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.AddAgentExtendProfile(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgentExtendProfileController) GetAgentExtendProfile() error {

	req := &rrmodel.UserProfileExtendRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.GetAgentExtendProfile(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AgentExtendProfileController) ListState() error {

	req := &rrmodel.StateRequest{}
	if err := m.Context.Bind(req); err != nil {
		return err
	}

	response := m.Controller.ListState(req)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
