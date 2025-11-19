package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) FetchAttractionQuote() error {

	request := &rrmodel.RequestAttractionQuoteByGuid{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetAttractionQuote(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) fetchAttractionQuoteStep2() error {

	request := &rrmodel.RequestAttractionQuoteStep2{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetAttractionQuoteStep2(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) fetchAttractionQuoteStep3() error {

	request := &rrmodel.RequestAttractionQuoteStep3{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetAttractionQuoteStep3(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) fetchAttractionQuoteBookingConfirm() error {

	request := &rrmodel.RequestAttractionQuoteBookingConfirm{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ConfirmAttractionQuoteBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
