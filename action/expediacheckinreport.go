package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type ExpediaCheckInReportAction struct {
	Context                *rrcontext.Context
	FutureReportRepository repository.IFutureReportRepository
}

func NewExpediaCheckInReportAction(context *rrcontext.Context) *ExpediaCheckInReportAction {
	return &ExpediaCheckInReportAction{
		Context:                context,
		FutureReportRepository: context.RepositoryFactory.CreateFutureReportRepository(),
	}
}

func (m *ExpediaCheckInReportAction) SearchReport(searchItem *model.ExpediaCheckInReportSearch) ([]*model.FutureReport, error) {

	results, err := m.FutureReportRepository.SearchExpediaCheckInReport(searchItem.Month)

	if err != nil {
		return nil, err
	}

	reports := []*model.FutureReport{}
	for _, data := range results {
		if data.ProviderId != 18 && data.ProviderId != 19 {
			continue
		}
		newData := &model.FutureReport{
			ProviderId:      data.ProviderId,
			ProfileId:       data.ProfileId,
			Provider:        data.Provider,
			NumBookings:     data.NumBookings,
			NetCost:         data.BookingTotalCost,
			RrRevenue:       data.BookingTotalRevenue,
			OtaCommission:   data.BookingTotalCommission,
			AgentCommission: data.BookingTotalCommissionPayout,
		}
		newData.Profile = utils.GetCountryFromProfile(newData.ProfileId)

		reports = append(reports, newData)
	}

	return reports, nil
}
