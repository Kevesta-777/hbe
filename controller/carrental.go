package controller

import (
	"roomres/action/carrental"
	"roomres/model"
	"roomres/rrcontext"
)

type CarRentalController struct {
	Context         *rrcontext.Context
	CarRentalAction *carrental.CarRentalAction
}

func NewCarRentalController(context *rrcontext.Context) *CarRentalController {
	return &CarRentalController{
		Context:         context,
		CarRentalAction: carrental.NewCarRentalAction(context),
	}
}

func (m *CarRentalController) SearchCarRentalLocation(request *model.CarRentalLocationSearchRequest) *JsonResponse {

	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.CarRentalAction.SearchCarRentalLocation(request.Query),
		Error: nil,
	}
}

func (m *CarRentalController) GetCarRentalLocation(request *model.CarRentalGetLocationRequest) *JsonResponse {

	if request.Id == 0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.CarRentalAction.GetCarRentalLocation(request.Id),
		Error: nil,
	}
}

// func (m *CarRentalController) SearchCarRentalNames(request *carrentalModel.CarRentalSearchIndexRequest) *JsonResponse {

// 	if request.Query == "" {
// 		return &JsonResponse{
// 			Error: &JsonResponseError{Message: "Operation is not allowed"},
// 		}
// 	}

// 	return &JsonResponse{
// 		Body:  m.CarRentalAction.ListNameSearchIndexes(request),
// 		Error: nil,
// 	}
// }

func (m *CarRentalController) SearchCarRental(request *model.CarRentalSearchRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.CarRentalAction.SearchCarRentals(request),
		Error: nil,
	}
}

func (m *CarRentalController) RateRule(request *model.CarRentalRateRuleRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.CarRentalAction.GetDetail(request),
		Error: nil,
	}
}

// func (m *CarRentalController) GetDetail(request *model.CarRentalDetailRequest) *JsonResponse {
// 	//check validation

// 	return &JsonResponse{
// 		Body:  m.CarRentalAction.GetDetailActivity(request),
// 		Error: nil,
// 	}
// }

/*
func (m *CarRentalController) MakeBooking(request *model.CarRentalBookingRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.CarRentalAction.MakeBooking(request),
		Error: nil,
	}
}

*/
