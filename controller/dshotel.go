package controller

import (
	"fmt"
	"roomres/action"
	"roomres/action/auth"
	"roomres/model"
	"roomres/rrcontext"
	"time"
)

type DsHotelController struct {
	Context                       *rrcontext.Context
	DirectSupplierInventoryAction *action.DirectSupplierInventoryAction
	AuthAction                    *auth.AuthAction
	UserTransactionAction         *action.UserTransactionAction
}

func NewDsHotelController(context *rrcontext.Context) *DsHotelController {
	return &DsHotelController{
		Context:                       context,
		DirectSupplierInventoryAction: action.NewDirectSupplierInventoryAction(context),
	}
}

func (m *DsHotelController) GetRooms(hotelId int) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	rooms, err := m.DirectSupplierInventoryAction.GetRooms(hotelId)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Get Supplier is failed"},
		}
	}
	return &JsonResponse{
		Body: rooms,
	}
}

func (m *DsHotelController) GetBookings() *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	rooms, err := m.DirectSupplierInventoryAction.GetBookings()
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Get Supplier is failed"},
		}
	}
	return &JsonResponse{
		Body: rooms,
	}
}
func (m *DsHotelController) UpdateHcn(request *model.UpdatHcnRequest) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	err := m.DirectSupplierInventoryAction.UpdateHcn(request)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Update failed"},
		}
	}
	msg := fmt.Sprintf("HCN %s has been added to Bookinig %d", request.Hcn, request.BookingId)
	return &JsonResponse{
		Body: msg,
	}
}

func (m *DsHotelController) BatchUpdate(request *model.DsAvailabilityBatchUpdateRequest) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	err := m.DirectSupplierInventoryAction.BatchUpdate(request)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Batchupdate is failed"},
		}
	}
	return &JsonResponse{
		Body: "Batch update success!",
	}
}

func (m *DsHotelController) GetDsHotels(searchWord string) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	hotels, err := m.DirectSupplierInventoryAction.SearchHotels(searchWord)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Get Hotels failed"},
		}
	}
	return &JsonResponse{
		Body: hotels,
	}
}

func (m *DsHotelController) GetHotel(id int) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	fmt.Println("get hotell///", id)
	// return nil
	hotel, err := m.DirectSupplierInventoryAction.GetHotel(id)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Get Hotel failed"},
		}
	}
	return &JsonResponse{
		Body: hotel,
	}
}

func (m *DsHotelController) GetDsHotel(id int) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	hotels, err := m.DirectSupplierInventoryAction.GetHotel(id)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Get Hotels failed"},
		}
	}
	return &JsonResponse{
		Body: hotels,
	}
}

func (m *DsHotelController) CreateRoom(request *model.DsRoomRequest) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	room, err := m.DirectSupplierInventoryAction.SaveRoom(request)

	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Saving Room failed"},
		}
	}
	return &JsonResponse{
		Body: room,
	}
}

func (m *DsHotelController) GetRoomDetail(request *model.DsRoomDetailRequest) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	roomDetails, err := m.DirectSupplierInventoryAction.GetRoomDetail(request)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Getting room failed"},
		}
	}
	return &JsonResponse{
		Body: roomDetails,
	}
}

func (m *DsHotelController) GetMonthList() *JsonResponse {

	months := []*model.DsMonth{}
	now := time.Now()
	currentYear, currentMonth, _ := now.Date()
	currentLocation := now.Location()

	firstOfMonth := time.Date(currentYear, currentMonth, 1, 0, 0, 0, 0, currentLocation)

	for i := 0; i < 24; i++ {
		tempDate := firstOfMonth.AddDate(0, i, 0)
		month := &model.DsMonth{
			Year:         tempDate.Year(),
			Month:        int(tempDate.Month()),
			DisplayValue: tempDate.Format("2006-Jan"),
		}
		months = append(months, month)
	}

	return &JsonResponse{
		Body: months,
	}
}

func (m *DsHotelController) ExportDsExcel(request *model.DsRoomDetailRequest) ([]byte, error) {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return []byte{}, nil
	}

	roomDetails, err := m.DirectSupplierInventoryAction.ExportDsExcel(request)
	return roomDetails, err
}

func (m *DsHotelController) ExportConfirmedBookings(request *model.DsRoomDetailRequest) ([]byte, error) {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return []byte{}, nil
	}

	roomDetails, err := m.DirectSupplierInventoryAction.ExportConfirmedBookings(request)
	return roomDetails, err
}

func (m *DsHotelController) UpdateRate(request *model.DsRateUpdateRequest) *JsonResponse {

	if !m.Context.User.SettingsCheckAllowManageInventory() {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed."},
		}
	}

	// return nil
	roomDetails, err := m.DirectSupplierInventoryAction.UpdateRate(request)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Save Room"},
		}
	}
	return &JsonResponse{
		Body: roomDetails,
	}
}
