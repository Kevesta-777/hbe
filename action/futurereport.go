package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type FutureReportAction struct {
	Context                *rrcontext.Context
	FutureReportRepository repository.IFutureReportRepository
}

func NewFutureReportAction(context *rrcontext.Context) *FutureReportAction {
	return &FutureReportAction{
		Context:                context,
		FutureReportRepository: context.RepositoryFactory.CreateFutureReportRepository(),
	}
}

func (m *FutureReportAction) SearchReport(searchItem *model.FutureReportSearch) ([]*model.FutureReport, error) {

	results, err := m.FutureReportRepository.SearchReport(searchItem.ProfileId, searchItem.DateId)

	if err != nil {
		return nil, err
	}

	reports := []*model.FutureReport{}
	totalNumBookings := 0
	totalNetCost := 0.0
	totalRrRevenue := 0.0
	totalOtaCommission := 0.0
	totalAgentCommission := 0.0
	totalProfit := 0.0

	for _, data := range results {
		newData := &model.FutureReport{
			ProviderId:      data.ProviderId,
			ProfileId:       data.ProfileId,
			Provider:        data.Provider,
			NumBookings:     data.NumBookings,
			NetCost:         data.BookingTotalCost,
			RrRevenue:       data.BookingTotalRevenue,
			OtaCommission:   data.BookingTotalCommission,
			AgentCommission: data.BookingTotalCommissionPayout,
			Profit:          data.Profit,
		}
		newData.Profile = utils.GetCountryFromProfile(newData.ProfileId)

		totalNumBookings += newData.NumBookings
		totalNetCost += newData.NetCost
		totalRrRevenue += newData.RrRevenue
		totalOtaCommission += newData.OtaCommission
		totalAgentCommission += newData.AgentCommission
		totalProfit += newData.Profit

		reports = append(reports, newData)
	}

	if len(reports) > 0 {
		reports = append(reports, &model.FutureReport{
			Profile:         reports[0].Profile,
			ProviderId:      reports[0].ProviderId,
			NumBookings:     totalNumBookings,
			NetCost:         totalNetCost,
			RrRevenue:       totalRrRevenue,
			OtaCommission:   totalOtaCommission,
			AgentCommission: totalAgentCommission,
			Profit:          totalProfit,
			ProfileId:       reports[0].ProfileId,
			Provider:        "Grand Total",
		})
	}

	return reports, nil
}
