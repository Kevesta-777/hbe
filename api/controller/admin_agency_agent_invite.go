package controller

import (
	"net/http"
	"strconv"

	. "roomres/api/model"

	"github.com/labstack/echo"
)

const (
	USER_STATUS_PENDING     int = 0
	USER_STATUS_APPROVED    int = 1
	USER_STATUS_INVITED     int = 2
	USER_STATUS_DELETED     int = 5
	USER_STATUS_DEACTIVATED int = 10
)

func (m *AdminAgencyController) GetAgentsFromFileImport() error {
	agencyId, err := strconv.Atoi(m.Context.Param("agencyId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "AgencyId Id must be int")
	}

	file, err := m.Context.FormFile("file")

	if err != nil {
		return m.Context.JSON(http.StatusInternalServerError, "File load fail!")
	}

	err, response := m.AgencyAction.GetAgentsFromFileImport(agencyId, file)
	if err != nil {
		return m.Context.JSON(http.StatusInternalServerError, "File format is wrong!")
	}
	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminAgencyController) RegisterAgents() error {
	request := &AgentsRegisterRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	response := m.AgencyAction.RegisterAgents(request)

	return m.Context.JSON(http.StatusOK, response)
}

func (m *AdminAgencyController) UpdateAgentToActivate() error {
	request := &UpdateAgentToActivateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	response := &UpdateAgentToActivateResponse{}
	if request.Status == USER_STATUS_DELETED || request.Status == USER_STATUS_DEACTIVATED {

		response = m.AgencyAction.UpdateAgentToActivate(request)
		m.EmailAction.SendAgentInvite(request.UserId)

		return m.Context.JSON(http.StatusOK, response)
	} else if request.Status == USER_STATUS_INVITED || request.Status == USER_STATUS_PENDING {

		if request.Status == USER_STATUS_INVITED {
			response = &UpdateAgentToActivateResponse{
				Result: true,
				Status: USER_STATUS_INVITED,
			}
		} else {
			response = &UpdateAgentToActivateResponse{
				Result: true,
				Status: USER_STATUS_PENDING,
			}
		}

		m.EmailAction.SendAgentInvite(request.UserId)
		return m.Context.JSON(http.StatusOK, response)
	} else {
		response = &UpdateAgentToActivateResponse{
			Result: false,
			Status: -1,
		}
		return m.Context.JSON(http.StatusOK, response)
	}
}
