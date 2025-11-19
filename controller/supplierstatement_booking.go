package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type SupplierStatementBookingController struct {
	Context *rrcontext.Context

	SupplierStatementBookingAction *action.SupplierStatementBookingAction
}

func NewSupplierStatementBookingController(context *rrcontext.Context) *SupplierStatementBookingController {
	return &SupplierStatementBookingController{
		Context: context,

		SupplierStatementBookingAction: action.NewSupplierStatementBookingAction(context),
	}
}

func (m *SupplierStatementBookingController) GetSupplierStatementBookings(searchItem *model.SupplierStatementBookingSearch) *JsonResponse {

	supplierstatementbookings, totalCount, err := m.SupplierStatementBookingAction.GetSupplierStatementBookings(searchItem)

	if err == nil {
		return &JsonResponse{
			Body: &model.SupplierStatementBookingPage{
				Total:                        totalCount,
				Offset:                       searchItem.Offset,
				PageSize:                     searchItem.Limit,
				SupplierStatementBookingList: supplierstatementbookings,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

}

func (m *SupplierStatementBookingController) GetSupplierStatementBooking(supplierStatementBooking *model.SupplierStatementBooking) *JsonResponse {

	supplierStatementBooking = m.SupplierStatementBookingAction.GetSupplierStatementBooking(supplierStatementBooking)

	return &JsonResponse{
		Body: supplierStatementBooking,
	}
}

func (m *SupplierStatementBookingController) CreateSupplierStatementBooking(supplierStatementBooking *model.SupplierStatementBooking) *JsonResponse {

	supplierStatementBooking = m.SupplierStatementBookingAction.CreateSupplierStatementBooking(supplierStatementBooking)

	return &JsonResponse{
		Body: supplierStatementBooking,
	}
}

func (m *SupplierStatementBookingController) UpdateSupplierStatementBooking(supplierStatementBooking *model.SupplierStatementBooking) *JsonResponse {

	supplierStatementBooking = m.SupplierStatementBookingAction.UpdateSupplierStatementBooking(supplierStatementBooking)

	return &JsonResponse{
		Body: supplierStatementBooking,
	}
}

func (m *SupplierStatementBookingController) DeleteSupplierStatementBooking(supplierStatementBooking *model.SupplierStatementBooking) *JsonResponse {

	err := m.SupplierStatementBookingAction.DeleteSupplierStatementBooking(supplierStatementBooking)

	if err == nil {
		return &JsonResponse{
			Body: "supplierStatementBooking delete success!",
		}
	} else {
		return &JsonResponse{
			Body: err,
		}
	}
}
