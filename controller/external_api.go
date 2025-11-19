package controller

import (
	rraction "roomres/action"
	auth2 "roomres/action/auth"
	action "roomres/action/externalapi"
	hotelprovidercontent2 "roomres/action/hotelprovidercontent"
	model "roomres/model/externalapi"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

type ExternalAPIController struct {
	Context *rrcontext.Context

	ExternalAPIAction          *action.ExternalAPIAction
	AuthActionSystem           *auth2.AuthAction
	HotelProviderContentAction *hotelprovidercontent2.HotelProviderContentAction
	Profiles                   []*repository.Profile
	RepositoryFactory          *repository.RepositoryFactory
	HotelDetailAction          *rraction.HotelDetailAction
}

func NewExternalAPIController(context *rrcontext.Context) *ExternalAPIController {
	return &ExternalAPIController{
		Context:           context,
		ExternalAPIAction: action.NewExternalAPIAction(context),
		AuthActionSystem:  auth2.NewAuthAction(context),
		HotelDetailAction: rraction.NewHotelDetailAction(context),
	}
}

func (m *ExternalAPIController) APILogin(request *model.ExternalAPIAuthRequest, authKey string) *JsonResponse {

	return &JsonResponse{
		Body:  m.ExternalAPIAction.APILogin(request, authKey),
		Error: nil,
	}
}
func (m *ExternalAPIController) PullBookingsIdsByCheckIn(request *model.BookingsSearch) *JsonResponse {

	return &JsonResponse{
		Body:  m.ExternalAPIAction.PullBookingsIdsByCheckIn(request),
		Error: nil,
	}

}
func (m *ExternalAPIController) PullBookingsIdsByModified(request *model.BookingsSearch) *JsonResponse {

	return &JsonResponse{
		Body:  m.ExternalAPIAction.PullBookingsIdsByModified(request),
		Error: nil,
	}

}
func (m *ExternalAPIController) PullBookingDetailsById(bookingId model.SearchBookingDetails) *JsonResponse {
	return &JsonResponse{
		Error: nil,
		Body:  m.ExternalAPIAction.PullBookingDetailsById(bookingId),
	}

}
func (m *ExternalAPIController) SearchForAvailabilityHotel(request *model.SearchSingleHotelRequest) *JsonResponse {
	if request == nil || request.Rooms == nil {
		return &JsonResponse{
			Error: &JsonResponseError{
				Message: "Invalid request: missing required fields",
			},
		}
	}

	searchResponse := m.ExternalAPIAction.PullSearchForAvailabilityHotel(request)
	if !request.ShowDetails {
		for _, searchItem := range searchResponse.RoomPacks {
			searchItem.TokenObj = nil
		}
	}
	return &JsonResponse{
		Body: searchResponse,
	}
}

func AdjustDateToYMD(date string) string {

	_, err := time.Parse(utils.LayoutYYYYMMDD, date)

	if err != nil {

		const (
			layoutFrom string = "02-Jan-2006"
		)

		d, err := time.Parse(layoutFrom, date)

		if err != nil {
			return date
		}

		return d.Format(utils.LayoutYYYYMMDD)
	}

	return date
}
func (m *ExternalAPIController) PreBooking(request *model.PrebookRequest) *JsonResponse {

	searchResponse := m.ExternalAPIAction.PreBooking(request)

	return &JsonResponse{
		Body: searchResponse,
	}
}
