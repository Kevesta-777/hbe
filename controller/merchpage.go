package controller

import (
	"roomres/action"
	"roomres/action/auth"
	"roomres/model"
	"roomres/rrcontext"
)

type MerchpageController struct {
	Context               *rrcontext.Context
	MerchpageAction       *action.MerchpageAction
	AuthAction            *auth.AuthAction
	UserTransactionAction *action.UserTransactionAction
}

func NewMerchpageController(context *rrcontext.Context) *MerchpageController {
	return &MerchpageController{
		Context:         context,
		MerchpageAction: action.NewMerchpageAction(context),
	}
}

func (m *MerchpageController) GetMerchpage(request *model.MerchPageRequest) *JsonResponse {

	merchpage, err := m.MerchpageAction.GetMerchpage(request)

	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "GetMerchpage is failed"},
		}
	}
	return &JsonResponse{
		Body: merchpage,
	}
}

func (m *MerchpageController) GetMerchpageList() *JsonResponse {

	merchpages := m.MerchpageAction.GetMerchpageList()

	return &JsonResponse{
		Body: merchpages,
	}
}

func (m *MerchpageController) GetMerchpageByGuid(id string) *JsonResponse {

	merchpage, err := m.MerchpageAction.GetMerchpageByGuid(id)

	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "GetMerchpageByGuid  failed."},
		}
	}
	return &JsonResponse{
		Body: merchpage,
	}
}

func (m *MerchpageController) GetMerchpageById(id int) *JsonResponse {

	merchpage, err := m.MerchpageAction.GetMerchpageById(id)

	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "GetMerchpageById  failed."},
		}
	}
	return &JsonResponse{
		Body: merchpage,
	}
}

func (m *MerchpageController) CreateMerchpage(request *model.NewMerchPageRequest) *JsonResponse {

	response := m.MerchpageAction.CreateMerchpage(request)

	return &JsonResponse{
		Body: response,
	}
}

func (m *MerchpageController) DeleteMerchpage(id int) *JsonResponse {

	response := m.MerchpageAction.DeleteMerchpage(id)

	return &JsonResponse{
		Body: response,
	}
}

func (m *MerchpageController) SearchMerchHotels(request *model.SearchMerchHotelsRequest) *JsonResponse {

	merchpages := m.MerchpageAction.SearchMerchHotels(request)

	return &JsonResponse{
		Body: merchpages,
	}
}

func (m *MerchpageController) SearchMerchHotelsWithAddress(request *model.SearchMerchHotelsRequest) *JsonResponse {

	merchpages := m.MerchpageAction.SearchMerchHotelsWithAddress(request)

	return &JsonResponse{
		Body: merchpages,
	}
}

func (m *MerchpageController) SearchAttractions(request *model.SearchAttractionsRequest) *JsonResponse {

	attractions := m.MerchpageAction.SearchAttractions(request)

	return &JsonResponse{
		Body: attractions,
	}
}
