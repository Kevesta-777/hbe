package controller

import (
	"net/http"
	rrmodel "roomres/model"
	"roomres/repository"
)

func (m *ItineraryController) CreateAttractionItinerary() error {

	request := &rrmodel.AttractionItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.CreateAttractionItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CreateItineraryAttractionHold() error {

	request := &rrmodel.AttractionHoldRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateItineraryAttractionHold(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) AddAttractionBookingToItinerary() error {

	request := &rrmodel.AttractionItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.AddAttractionBookingToItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

// func (m *ItineraryController) DeleteItineraryAttraction() error {

// 	request := &repository.ItineraryBookingRequest{}
// 	if err := m.Context.Bind(request); err != nil {
// 		return err
// 	}

// 	response := m.Controller.DeleteItineraryAttraction(request)

// 	if response.Error == nil {
// 		return m.Context.JSON(http.StatusOK, response.Body)
// 	} else {
// 		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
// 	}
// }

// func (m *ItineraryController) ConfirmSingleAttraction() error {

// 	//fmt.Printf("confirmation requested \n")

// 	request := &repository.ConfirmSingleBookingRequest{}
// 	if err := m.Context.Bind(request); err != nil {
// 		return err
// 	}

// 	response := m.Controller.ConfirmSingleAttraction(request)

// 	if response.Error == nil {
// 		return m.Context.JSON(http.StatusOK, response.Body)
// 	} else {
// 		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
// 	}
// }

func (m *ItineraryController) CancelAttraction() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CancelAttraction(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeleteAttraction() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteAttraction(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
