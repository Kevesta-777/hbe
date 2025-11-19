package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type SegmentationController struct {
	Context *rrcontext.Context

	SegmentationReportAction *action.SegmentationReportAction
}

func NewSegmentationController(rrContext *rrcontext.Context) *SegmentationController {
	return &SegmentationController{
		Context: rrContext,

		SegmentationReportAction: action.NewSegmentataionAction(rrContext),
	}
}
func (m *SegmentationController) GetMatrix(request *model.SegmentationMatrixRequest) []*model.SegmentationReportItem {

	return m.SegmentationReportAction.GetMatrix(request)
}

func (m *SegmentationController) GetAgentsListReport(request *model.AgentsListsSearch) *JsonResponse {

	loyaltyReports, totalCount, err := m.SegmentationReportAction.ListAgentsReport(request)

	if err == nil {
		return &JsonResponse{
			Body: &model.AgentsListsReportPage{
				Total:             totalCount,
				Offset:            request.Offset,
				PageSize:          request.Limit,
				LoyaltyReportList: loyaltyReports,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
}
