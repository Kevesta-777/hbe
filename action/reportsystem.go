package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

type ReportSystemAction struct {
	Context *rrcontext.Context

	RptBookingReportRepository repository.IRptBookingReportRepository
	RptDateRepository          repository.IRptDateRepository
}

func NewReportSystemAction(context *rrcontext.Context) *ReportSystemAction {
	return &ReportSystemAction{
		Context: context,

		RptBookingReportRepository: context.RepositoryFactory.CreateRptBookingReportRepository(),
		RptDateRepository:          context.RepositoryFactory.CreateRptDateRepository(),
	}
}

func (m *ReportSystemAction) GetReportMonths() []*model.RptDate {
	rptDates := m.RptDateRepository.GetAll()

	result := []*model.RptDate{}
	for _, data := range rptDates {
		result = append(result, &model.RptDate{
			PeriodTypeId: data.Id,
			DateValue:    data.DateValue,
		})
	}

	return result
}

func (m *ReportSystemAction) SearchMonthReport(searchRequest *model.MonthReportSearch) []*model.RptBookingReport {
	return m.SearchMonthReportFull_V2(searchRequest, false)
}

func (m *ReportSystemAction) SearchMonthReport_old(searchRequest *model.MonthReportSearch) []*model.RptBookingReport {
	results := m.RptBookingReportRepository.SearchMonthReportFull(searchRequest.ReportType, searchRequest.Month, searchRequest.ProfileId)

	result := []*model.RptBookingReport{}
	for _, data := range results {
		result = append(result, &model.RptBookingReport{
			ReportTypeId:    data.ReportTypeId,
			DateFromId:      data.DateFromId,
			DateToId:        data.DateToId,
			ProviderId:      data.ProviderId,
			Provider:        data.Provider,
			NumBookings:     data.NumBookings,
			NumRoomnights:   data.NumRoomnights,
			NetCost:         data.NetCost,
			RrRevenue:       data.RrRevenue,
			OtaCommission:   data.OtaCommission,
			AgentCommission: data.AgentCommission,
			RrCommission:    data.RrCommission,
			RrProfit:        data.RrProfit,
			PointsEarned:    data.PointsEarned,
			ProfileId:       data.ProfileId,
		})
	}

	return result
}

func (m *ReportSystemAction) SearchMonthReportFull(searchRequest *model.MonthReportSearch) []*model.RptBookingReport {
	return m.SearchMonthReportFull_V2(searchRequest, true)
}

func (m *ReportSystemAction) SearchMonthReportFull_old(searchRequest *model.MonthReportSearch) []*model.RptBookingReport {
	results := m.RptBookingReportRepository.SearchMonthReportFull(searchRequest.ReportType, searchRequest.Month, searchRequest.ProfileId)

	result := []*model.RptBookingReport{}
	totalNumBookings := 0
	totalNumRoomnights := 0
	totalNetCost := 0.0
	totalRrRevenue := 0.0
	totalOtaCommission := 0.0
	totalAgentCommission := 0.0
	totalRrCommission := 0.0
	totalRrProfit := 0.0
	totalPointsEarned := 0.0
	for _, data := range results {
		newData := &model.RptBookingReport{
			ReportTypeId:    data.ReportTypeId,
			DateFromId:      data.DateFromId,
			DateToId:        data.DateToId,
			ProviderId:      data.ProviderId,
			NumBookings:     data.NumBookings,
			NumRoomnights:   data.NumRoomnights,
			NetCost:         data.NetCost,
			RrRevenue:       data.RrRevenue,
			OtaCommission:   data.OtaCommission,
			AgentCommission: data.AgentCommission,
			RrCommission:    data.RrCommission,
			RrProfit:        data.RrProfit,
			PointsEarned:    data.PointsEarned,
			ProfileId:       data.ProfileId,
			Provider:        data.Provider,
			Month:           data.Month,
		}

		totalNumBookings += data.NumBookings
		totalNumRoomnights += data.NumRoomnights
		totalNetCost += data.NetCost
		totalRrRevenue += data.RrRevenue
		totalOtaCommission += data.OtaCommission
		totalAgentCommission += data.AgentCommission
		totalRrCommission += data.RrCommission
		totalRrProfit += data.RrProfit
		totalPointsEarned += data.PointsEarned

		newData.Profile = utils.GetCountryFromProfile(newData.ProfileId)

		switch newData.ReportTypeId {
		case 1:
			newData.ReportType = "Confirmed By Paid Date"
		case 2:
			newData.ReportType = "Defered By Paid Date"
		case 3:
			newData.ReportType = "Confirmed By Check-in Date"
		case 4:
			newData.ReportType = "Defered By Check-in Date"
		}

		result = append(result, newData)
	}

	if len(result) > 0 {
		result = append(result, &model.RptBookingReport{
			ReportTypeId:    result[0].ReportTypeId,
			ReportType:      result[0].ReportType,
			Profile:         result[0].Profile,
			DateFromId:      result[0].DateFromId,
			DateToId:        result[0].DateToId,
			ProviderId:      result[0].ProviderId,
			NumBookings:     totalNumBookings,
			NumRoomnights:   totalNumRoomnights,
			NetCost:         totalNetCost,
			RrRevenue:       totalRrRevenue,
			OtaCommission:   totalOtaCommission,
			AgentCommission: totalAgentCommission,
			RrCommission:    totalRrCommission,
			RrProfit:        totalRrProfit,
			PointsEarned:    totalPointsEarned,
			ProfileId:       result[0].ProfileId,
			Provider:        "Grand Total",
			Month:           result[0].Month,
		})
	}

	return result
}

func (m *ReportSystemAction) GenerateReport(reportType int, currentDate string) error {
	return m.GenerateReport_V2(reportType, currentDate)
}

func (m *ReportSystemAction) GenerateReport_old(reportType int, currentDate string) error {

	rptDates := m.RptDateRepository.Search(currentDate)
	if len(rptDates) != 2 {
		return fmt.Errorf("There is not period to search")
	}
	fmt.Println("GenerateReport", reportType, currentDate, rptDates[0].DateValue.Format("2006-01-02"), rptDates[1].DateValue.Format("2006-01-02"))
	profiles := []int{1, 2}

	for _, profile := range profiles {
		reportsA := m.RptBookingReportRepository.GetBookingReportsBeforeDate(rptDates[0].DateValue.Format("2006-01-02"), reportType, profile)
		reportsB := m.RptBookingReportRepository.GetReportsBeforeDate(rptDates[1].DateValue.AddDate(0, 0, 2).Format("2006-01-02"), reportType, profile)

		//calc reportA - reportB
		reportsC := []*repository.RptBookingReport{}
		for _, report := range reportsA {

			reportBI := From(reportsB).Where(func(i interface{}) bool {
				return i.(*repository.RptBookingReport).ProviderId == report.ProviderId
			}).First()

			if reportBI == nil && report.NumBookings > 0 {
				reportsC = append(reportsC, report)
			} else {
				reportB := reportBI.(*repository.RptBookingReport)

				// NumBookings
				// NumRoomnights
				// NetCost
				// RrRevenue
				// OtaCommission
				// AgentCommission
				// RrCommission
				// RrProfit
				// PointsEarned
				report.NumBookings -= reportB.NumBookings
				report.NumRoomnights -= reportB.NumRoomnights
				report.NetCost -= reportB.NetCost
				report.RrRevenue -= reportB.RrRevenue
				report.OtaCommission -= reportB.OtaCommission
				report.AgentCommission -= reportB.AgentCommission
				report.RrCommission -= reportB.RrCommission
				report.RrProfit -= reportB.RrProfit
				report.PointsEarned -= reportB.PointsEarned

				if report.NumBookings > 0 {
					reportsC = append(reportsC, report)
				}
			}
		}

		fmt.Println("GenerateReport - result", len(reportsA), len(reportsB), len(reportsC))
		for _, report := range reportsC {
			report.DateFromId = rptDates[1].Id
			report.DateToId = rptDates[0].Id
			report.ReportTypeId = reportType
			report.ProfileId = profile

			if m.RptBookingReportRepository.GetByPeriod(report.DateFromId, report.DateToId, report.ReportTypeId, report.ProviderId, profile) == nil {
				m.RptBookingReportRepository.Save(report)
			}
		}
	}

	return nil
}
