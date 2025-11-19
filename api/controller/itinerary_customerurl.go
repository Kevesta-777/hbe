package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) CustomerQuoteStep1Open() error {

	request := &rrmodel.RequestItineraryCustomerUrlStep1Open{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CustomerQuoteStep1Open(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetCustomerQuoteWithItinerary() error {

	request := &rrmodel.RequestItineraryQuote{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetCustomerQuoteWithItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CustomerQuoteStep1Confirm() error {

	request := &rrmodel.RequestItineraryCustomerUrlStep1Confirm{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CustomerQuoteStep1Confirm(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CreateItineraryDefaultQuota() error {

	request := &rrmodel.RequestItineraryDefaultQuota{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateItineraryDefaultQuota(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) UpdateCustomerQuote() error {

	request := &rrmodel.RequestItineraryCustomerUrlStep1Confirm{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateCustomerQuote(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) GetFbInterQuotePage() error {

	id := m.Context.QueryParams().Get("id")

	if id == "" {
		return m.Context.HTML(http.StatusInternalServerError, "id is missing")
	}

	response := m.Controller.GetFbInterQuotePage(id)

	if response.Error == nil {
		return m.Context.HTML(http.StatusOK, response.Body.(string))
	} else {
		return m.Context.HTML(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) FetchCustomerQuote() error {

	request := &rrmodel.RequestItineraryCustomerQuoteByGuid{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetCustomerQuote(request.Id)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) LikeCustomerQuote() error {

	request := &rrmodel.RequestCustomerQuoteLike{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.LikeCustomerQuote(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CustomizeCloneQuote1() error {

	request := &rrmodel.RequestCustomizeQuote1{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CustomizeCloneQuote1(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CustomizeCloneQuote2() error {

	request := &rrmodel.RequestCustomizeQuote2{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CustomizeCloneQuote2(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CustomizeCloneQuoteErrorReport() error {

	request := &rrmodel.RequestCustomizeQuoteErrorReport{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CustomizeCloneQuoteErrorReport(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ItineraryVoucherFromQuote() error {

	request := &rrmodel.RequestItineraryCustomerQuote{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryVoucherFromQuote(request.Id)

	return m.Context.String(http.StatusOK, (string(response.Body.(*rrmodel.Coupon).Body)))
}
