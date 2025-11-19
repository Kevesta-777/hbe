package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) CloneItineraryPreRequest() error {

	request := &rrmodel.ItineraryClonePreRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CloneItineraryPreRequest(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ItineraryCloneStep1Open() error {

	request := &rrmodel.RequestItineraryCloneStep1Open{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryCloneStep1Open(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ItineraryCloneStep1Confirm() error {

	request := &rrmodel.RequestItineraryCloneStep1Confirm{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryCloneStep1Confirm(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ItineraryCloneStep2Open() error {

	request := &rrmodel.RequestItineraryCloneStep2Open{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryCloneStep2Open(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ItineraryCloneStep2Confirm() error {

	request := &rrmodel.RequestItineraryCloneStep2Confirm{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryCloneStep2Confirm(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CloneItineraryComplete() error {

	request := &rrmodel.ItineraryCloneRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CloneItineraryComplete(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetItineraryCloneUnavailbleInformation() error {

	request := &rrmodel.RequestItineraryUnavailableInformation{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetItineraryCloneUnavailbleInformation(request.ItineraryId)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
