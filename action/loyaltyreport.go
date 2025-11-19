package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type LoyaltyReportAction struct {
	Context                        *rrcontext.Context
	LoyaltySummaryReportRepository repository.ILoyaltySummaryReportRepository
}

func NewLoyaltyReportAction(context *rrcontext.Context) *LoyaltyReportAction {
	return &LoyaltyReportAction{
		Context:                        context,
		LoyaltySummaryReportRepository: context.RepositoryFactory.CreateLoyaltySummaryReportRepository(),
	}
}

func (m *LoyaltyReportAction) GenerateReport(month int) {

	m.LoyaltySummaryReportRepository.GenerateReport(month)
}

func (m *LoyaltyReportAction) SearchReport(searchItem *model.LoyaltyReportSearch) ([]*model.LoyaltyReport, error) {

	results, err := m.LoyaltySummaryReportRepository.SearchReport(searchItem.Month)

	if err != nil {
		return nil, err
	}

	reports := []*model.LoyaltyReport{}
	for _, data := range results {
		newData := &model.LoyaltyReport{
			DateId:                         data.DateId,
			ProfileId:                      data.ProfileId,
			PointsPending:                  data.PointsPending,
			PointsEarnedCurrent:            data.PointsEarnedCurrent,
			PointsEarnedCurrentAll:         data.PointsEarnedCurrentAll,
			PointLiveCurrent:               data.PointLiveCurrent,
			PointUsedFutureCheckin:         data.PointUsedFutureCheckin,
			PointCurrentUsedCurrentCheckin: data.PointCurrentUsedCurrentCheckin,
			PointUsedCurrentCheckin:        data.PointUsedCurrentCheckin,
			PointTotalBalanceLive:          data.PointTotalBalanceLive,
			PointTotalBalancePending:       data.PointTotalBalancePending,
			PointTotalBalanceAll:           data.PointTotalBalanceAll,
			PointTotalMarketing:            data.PointTotalMarketing,
			PointTotalUsedFuture:           data.PointTotalUsedFuture,
			PointTotalUsedPast:             data.PointTotalUsedPast,
		}
		newData.Profile = utils.GetCountryFromProfile(newData.ProfileId)

		reports = append(reports, newData)
	}

	return reports, nil
}
