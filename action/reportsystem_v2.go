package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ReportSystemAction) SearchMonthReportFull_V2(searchRequest *model.MonthReportSearch, includeTotal bool) []*model.RptBookingReport {

	if searchRequest.RawData == 1 {
		return m.SearchMonthReportFull_RawData_V2(searchRequest, includeTotal)
	}

	return m.SearchMonthReportFull_Month_V2(searchRequest, includeTotal)
}

func (m *ReportSystemAction) SearchMonthReportFull_Month_V2(searchRequest *model.MonthReportSearch, includeTotal bool) []*model.RptBookingReport {

	resultsMonthPrevious := m.RptBookingReportRepository.SearchMonthReportFull(searchRequest.ReportType, searchRequest.Month-1, searchRequest.ProfileId)

	resultsMonthPreviousIndexed := map[int]*repository.RptBookingReportFull{}
	for _, previous := range resultsMonthPrevious {
		resultsMonthPreviousIndexed[previous.ProviderId] = previous
	}

	resultsMonthRequested := m.RptBookingReportRepository.SearchMonthReportFull(searchRequest.ReportType, searchRequest.Month, searchRequest.ProfileId)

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

	for _, data := range resultsMonthRequested {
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

		if previous, ok := resultsMonthPreviousIndexed[newData.ProviderId]; ok {

			newData.NumBookings -= previous.NumBookings
			newData.NumRoomnights -= previous.NumRoomnights
			newData.NetCost -= previous.NetCost
			newData.RrRevenue -= previous.RrRevenue
			newData.OtaCommission -= previous.OtaCommission
			newData.AgentCommission -= previous.AgentCommission
			newData.RrCommission -= previous.RrCommission
			newData.RrProfit -= previous.RrProfit
			newData.PointsEarned -= previous.PointsEarned
		}

		totalNumBookings += newData.NumBookings
		totalNumRoomnights += newData.NumRoomnights
		totalNetCost += newData.NetCost
		totalRrRevenue += newData.RrRevenue
		totalOtaCommission += newData.OtaCommission
		totalAgentCommission += newData.AgentCommission
		totalRrCommission += newData.RrCommission
		totalRrProfit += newData.RrProfit
		totalPointsEarned += newData.PointsEarned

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

	if len(result) > 0 && includeTotal {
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

func (m *ReportSystemAction) SearchMonthReportFull_RawData_V2(searchRequest *model.MonthReportSearch, includeTotal bool) []*model.RptBookingReport {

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

	if len(result) > 0 && includeTotal {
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

func (m *ReportSystemAction) GenerateReport_V2(reportType int, currentDate string) error {

	rptDates := m.RptDateRepository.Search(currentDate)
	if len(rptDates) != 2 {
		return fmt.Errorf("There is not period to search")
	}
	fmt.Println("GenerateReport", reportType, currentDate, rptDates[0].DateValue.Format("2006-01-02"), rptDates[1].DateValue.Format("2006-01-02"))
	profiles := []int{1, 2}

	for _, profile := range profiles {
		reportsA := m.RptBookingReportRepository.GetBookingReportsBeforeDate(rptDates[0].DateValue.Format("2006-01-02"), reportType, profile)

		fmt.Println("GenerateReport - result", len(reportsA))
		for _, report := range reportsA {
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
