package controller

import (
	"encoding/json"
	"fmt"
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

type HotelDetailController struct {
	Context *rrcontext.Context

	HotelDetailAction *action.HotelDetailAction
}

func NewHotelDetailController(context *rrcontext.Context) *HotelDetailController {
	return &HotelDetailController{
		Context:           context,
		HotelDetailAction: action.NewHotelDetailAction(context),
	}
}

func (m *HotelDetailController) GetCountryList() *JsonResponse {
	response := m.HotelDetailAction.GetCountryList()

	return &JsonResponse{
		Body: response,
	}
}

func (m *HotelDetailController) GetPaymentMethods(userId int) *JsonResponse {
	response := m.HotelDetailAction.GetPaymentMethods(userId)

	return &JsonResponse{
		Body: response,
	}
}

func (m *HotelDetailController) GetCreditLimitInfo(userId int) *JsonResponse {
	response := m.HotelDetailAction.GetCreditLimitInfo(userId)
	creditAllowed := m.Context.Agency.SettingsCheckCreditLimit()
	isAdmin := m.Context.User.IsAdmin()
	if creditAllowed && isAdmin {
		return &JsonResponse{
			Body: response,
		}
	} else {
		return &JsonResponse{
			Body: "Operation is not allowed",
		}
	}

}

func (m *HotelDetailController) GetUserSetting(userId int) *JsonResponse {
	response := m.HotelDetailAction.GetUserSetting(userId)

	return &JsonResponse{
		Body: response,
	}
}

func (m *HotelDetailController) GetInventory(request *model.HotelDetailRequest) *JsonResponse {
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

	result := m.HotelDetailAction.PrepareAdditionalInventorySources(request)

	return &JsonResponse{
		Body: result,
	}
}

func (m *HotelDetailController) GetHotelDetail(request *model.HotelDetailRequest) *JsonResponse {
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

	resp := m.HotelDetailAction.PrepareMainInventorySource(request)

	return &JsonResponse{
		Body: resp,
	}
}

func (m *HotelDetailController) GetHotelDetailForBooking(request *model.HotelDetailRequest) *JsonResponse {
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

	resp := m.HotelDetailAction.PrepareMainInventorySourceForBooking(request)

	return &JsonResponse{
		Body: resp,
	}
}

func (m *HotelDetailController) GetRoomCxlPolicy(request *model.RoomCxlPolicyRequest) *JsonResponse {

	resp := m.HotelDetailAction.GetRoomCxlPolicy(request)

	return &JsonResponse{
		Body: resp,
	}
}
