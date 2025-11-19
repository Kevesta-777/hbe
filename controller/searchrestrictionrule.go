package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type SearchRestrictionRuleController struct {
	Context                     echo.Context
	RRContext                   *rrcontext.Context
	SearchRestrictionRuleAction *action.SearchRestrictionRuleAction
}

func NewSearchRestrictionRuleController(rrContext *rrcontext.Context) *SearchRestrictionRuleController {
	return &SearchRestrictionRuleController{
		RRContext:                   rrContext,
		SearchRestrictionRuleAction: action.NewSearchRestrictionRuleAction(rrContext),
	}
}

func (m *SearchRestrictionRuleController) GetList() *JsonResponse {

	rules := m.SearchRestrictionRuleAction.SearchRestrictionRuleList()

	return &JsonResponse{
		Body:  rules,
		Error: nil,
	}

}

func (m *SearchRestrictionRuleController) GetCountries() *JsonResponse {

	countries := m.SearchRestrictionRuleAction.GetCountries()

	return &JsonResponse{
		Body:  countries,
		Error: nil,
	}

}

func (m *SearchRestrictionRuleController) CreateRule(request *model.CreateSearchRuleRequest) *JsonResponse {

	error := m.SearchRestrictionRuleAction.CreateRule(request)

	res := true
	if error != nil {
		res = false
	}
	return &JsonResponse{
		Body:  res,
		Error: nil,
	}

}

func (m *SearchRestrictionRuleController) UpdateRule(request *model.UpdateSearchRuleRequest) *JsonResponse {

	res := m.SearchRestrictionRuleAction.UpdateRule(request)

	return &JsonResponse{
		Body:  res,
		Error: nil,
	}

}
