package controller

import (
	"fmt"
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

const (
	MaxNumberOfRoooms int = 8
)

type SearchController struct {
	Context *rrcontext.Context

	HbeSearchAction *action.HbeSearchAction
}

func NewSearchController(context *rrcontext.Context) *SearchController {
	return &SearchController{
		Context:         context,
		HbeSearchAction: action.NewHbeSearchAction(context),
	}
}

func (m *SearchController) Search(request *model.SearchRequest) *JsonResponse {

	if m.Context.Agency.Status != 1 || m.Context.User.Status != 1 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	request = m.HbeSearchAction.AdjustSearchRequest(request)

	if request.MaxPrice > 0.0 || request.MinPrice > 0.0 {

		if request.MinPrice > request.MaxPrice {
			return &JsonResponse{
				Error: &JsonResponseError{Message: "Max price cannot be less than min price"},
			}
		}
	}

	if len(request.RequestedRooms) > MaxNumberOfRoooms {
		return &JsonResponse{
			Error: &JsonResponseError{Message: fmt.Sprintf("Booking cannot exceed the maximum of %d rooms.", MaxNumberOfRoooms)},
		}
	}

	if request.CheckOutTime.Sub(request.CheckInTime).Hours()/24.0 <= 0.0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Departure date must be after arrival date."},
		}
	}

	if request.CheckOutTime.Sub(request.CheckInTime).Hours()/24.0 > 28.0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Booking period cannot be more than 28 days."},
		}
	}

	now := utils.GetLocalCompanyTime(time.Now())

	if request.CheckInTime.Sub(now.Add(-time.Hour*24)).Hours()/24.0 < -1.0 {

		return &JsonResponse{
			Error: &JsonResponseError{Message: "Booking cannot be made in the past."},
		}
	}

	if request.CheckInTime.Sub(now).Hours()/24.0 > 730 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Booking cannot be made more than 24 months away."},
		}
	}

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	logScope.LogEvent(utils.EventTypeError, "SEARCH-LOG", fmt.Sprintf("search-log from %d / %d / %d / %s / %s", request.AgencyId, request.UserId, request.AutocompleteId, request.CheckIn, request.CheckOut))

	/*fmt.Print("-----------Headers \n")
	for k, v := range m.Context.Request.Header {

		fmt.Printf(">>>%s<<< ::: >>>%s<<< \n", k, v)
	}
	fmt.Print("-----------Headers END \n")*/

	action.PopulateBaseRequestHeadersInfo(&request.BaseRequest, m.Context.Request.Header)

	return &JsonResponse{
		Body:  m.HbeSearchAction.Search(request),
		Error: nil,
	}
}
