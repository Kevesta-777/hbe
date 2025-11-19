package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type SegmentationReportAction struct {
	Context                  *rrcontext.Context
	LoyaltySegmentRepository repository.ILoyaltySegmentRepository
}

func NewSegmentataionAction(context *rrcontext.Context) *SegmentationReportAction {

	return &SegmentationReportAction{
		Context:                  context,
		LoyaltySegmentRepository: context.RepositoryFactory.CreateLoyaltySegmentRepository(),
	}
}

func (m *SegmentationReportAction) GetMatrix(request *model.SegmentationMatrixRequest) []*model.SegmentationReportItem {

	profileId := request.ProfileId
	agentStatus := request.Status

	reportData := []*model.SegmentationReportItem{}

	segmentItems := m.LoyaltySegmentRepository.ListSegmentItems(profileId, agentStatus)

	for _, segmentItem := range segmentItems {
		reportData = append(reportData, &model.SegmentationReportItem{
			ColNum:                segmentItem.ColNum,
			RowNum:                segmentItem.RowNum,
			NumAgents:             segmentItem.NumAgents,
			NumBookings:           segmentItem.NumBookings,
			NumAgentsBooked:       segmentItem.NumAgentsBooked,
			NumAgentsDidNotBooked: segmentItem.NumAgentsDidNotBooked,
			TotalProfitP30d:       segmentItem.TotalProfitP30d,
			TotalTtvP30d:          segmentItem.TotalTtvP30d,
		})
	}

	return reportData
}

func (m *SegmentationReportAction) ListAgentsReport(request *model.AgentsListsSearch) ([]*model.SegmentationListsItem, int, error) {

	var profileId, agentStatus, rowNum, colNum int

	agentsListReport := []*model.SegmentationListsItem{}

	profileId = request.QueryList.ProfileId
	agentStatus = request.QueryList.Status
	colNum = request.QueryList.ColNum
	rowNum = request.QueryList.RowNum
	agentType := request.QueryList.AgentType

	agentsList, totalCount, err := m.LoyaltySegmentRepository.AgentsListReportPage(profileId, agentStatus, rowNum, colNum, agentType, request.Limit, request.Offset)
	for _, item := range agentsList {
		agentsListReportItem := &model.SegmentationListsItem{}

		agentsListReportItem.AgentId = item.AgentId
		agentsListReportItem.Name = item.Name
		agentsListReportItem.AgencyName = item.AgencyName
		agentsListReportItem.SignUpDate = item.SignUpDate
		agentsListReportItem.LoyaltyTierLevel = item.LoyaltyTierLevel
		agentsListReportItem.Status = item.Status

		agentsListReport = append(agentsListReport, agentsListReportItem)
	}

	return agentsListReport, totalCount, err
}
