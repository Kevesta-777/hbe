package controller

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/utils"
	"time"
)

func (m *HotelDetailController) GetHotelDetailContent(request *model.HotelDetailRequest) *JsonResponse {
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

	resp := m.HotelDetailAction.GetHotelContent(request)

	return &JsonResponse{
		Body: resp,
	}
}
func (m *HotelDetailController) GetHotelDetailRooms(request *model.HotelDetailRequest) *JsonResponse {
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

	request.CheckIn, request.CheckInTime = utils.AdjustDateToYMD(request.CheckIn)
	request.CheckOut, request.CheckOutTime = utils.AdjustDateToYMD(request.CheckOut)
	if request.PageIndex == 0 {
		request.PageIndex = 1
	}

	request.PageIndex -= 1

	if request.PageSize <= 0 || request.PageSize > 100 {
		request.PageSize = 25
	}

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
	resStr, _ := json.Marshal(request)
	fmt.Printf("request--xxx--> %s", resStr)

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

	resp := m.HotelDetailAction.GetHotelDetailRooms(request)

	return &JsonResponse{
		Body: resp,
	}
}
