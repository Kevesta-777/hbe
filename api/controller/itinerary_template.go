package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) CreateTemplateItinerary() error {

	request := &rrmodel.ItineraryTemplateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateTemplateItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) FinalizeTemplateItinerary() error {

	request := &rrmodel.ItineraryTemplateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.FinalizeTemplateItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CheckTemplateName() error {

	request := &rrmodel.RequestTemplateNameCheck{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CheckTemplateName(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) SearchTemplates() error {

	request := &rrmodel.ItinerarySearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchTemplates(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) SearchTemplatesDraft() error {

	request := &rrmodel.ItinerarySearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchTemplatesDraft(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) SearchGlobalTemplates() error {

	request := &rrmodel.ItinerarySearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchGlobalTemplates(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetAgencyLogos() error {

	response := m.Controller.GetAgencyLogos()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
