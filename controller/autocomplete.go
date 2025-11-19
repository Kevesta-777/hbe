package controller

import (
	autocomplete2 "roomres/action/autocomplete"
	"roomres/autocomplete"
	"roomres/rrcontext"
)

type AutocompleteController struct {
	Context            *rrcontext.Context
	AutocompleteAction *autocomplete2.AutocompleteAction
}

func NewAutocompleteController(context *rrcontext.Context) *AutocompleteController {
	return &AutocompleteController{
		Context:            context,
		AutocompleteAction: autocomplete2.NewAutocompleteAction(context),
	}
}

func (m *AutocompleteController) GetDestinationAutosuggestions(request *autocomplete.AutocompleteRequest) *JsonResponse {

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

	return &JsonResponse{
		Body:  m.AutocompleteAction.GetDestinationAutosuggestions(request),
		Error: nil,
	}
}

func (m *AutocompleteController) GetHotelAutosuggestions(request *autocomplete.AutocompleteHotelsRequest) *JsonResponse {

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

	return &JsonResponse{
		Body:  m.AutocompleteAction.GetHotelAutosuggestions(request),
		Error: nil,
	}
}

func (m *AutocompleteController) GetIdByHotelId(request *autocomplete.AutocompleteIdByHotelIdRequest) *JsonResponse {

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

	return &JsonResponse{
		Body:  m.AutocompleteAction.GetIdByHotelId(request),
		Error: nil,
	}
}
