package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) UpsellAttractionItinerary() error {

	request := &rrmodel.AttractionUpsellRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateAttractionUpsell(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CancelUpsellAttractionItinerary() error {

	request := &rrmodel.CancelAttractionUpsellRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CancelAttractionUpsell(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
