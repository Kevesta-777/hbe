package controller

import (
	"roomres/action/attraction"
	"roomres/model"
	attractionModel "roomres/model/attraction"
	"roomres/rrcontext"
)

type AttractionController struct {
	Context          *rrcontext.Context
	AttractionAction *attraction.AttractionAction
}

func NewAttractionController(context *rrcontext.Context) *AttractionController {
	return &AttractionController{
		Context:          context,
		AttractionAction: attraction.NewAttractionAction(context),
	}
}

func (m *AttractionController) SearchAttractionDestinations(request *model.AttractionDestinationSearchRequest) *JsonResponse {

	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AttractionAction.SearchAttractionDestination(request.Query),
		Error: nil,
	}
}

func (m *AttractionController) SearchAttractionNames(request *attractionModel.AttractionSearchIndexRequest) *JsonResponse {

	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AttractionAction.ListNameSearchIndexes(request),
		Error: nil,
	}
}

func (m *AttractionController) GetSegments() *JsonResponse {

	return &JsonResponse{
		Body:  m.AttractionAction.GetSegments(),
		Error: nil,
	}
}

func (m *AttractionController) SearchAttraction(request *model.AttractionSearchRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.AttractionAction.SearchAttractions(request),
		Error: nil,
	}
}

func (m *AttractionController) GetDetail(request *model.AttractionDetailRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.AttractionAction.GetDetailActivity(request),
		Error: nil,
	}
}

/*
func (m *AttractionController) MakeBooking(request *model.AttractionBookingRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.AttractionAction.MakeBooking(request),
		Error: nil,
	}
}

*/
