package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"
	// "github.com/dustin/go-humanize"
)

type SupplierPerformanceAction struct {
	Context                       *rrcontext.Context
	SupplierPerformanceRepository repository.ISupplierPerformanceRepository
}

func NewSupplierPerformanceAction(context *rrcontext.Context) *SupplierPerformanceAction {

	return &SupplierPerformanceAction{
		Context:                       context,
		SupplierPerformanceRepository: context.RepositoryFactory.CreateSupplierPerformanceRepository(),
	}
}

func (m *SupplierPerformanceAction) ListAll(request *model.SupplierPerformanceSearch) ([]*model.SupplierPerformance, int, error) {

	providerId := 0
	profileId := 0

	var dateFrom, dateTo time.Time
	response := []*model.SupplierPerformance{}
	query := request.QueryList
	if query != nil {
		providerId = query.ProviderId
		profileId = query.ProfileId
		dateFrom = utils.ConvertLocalToUTC(profileIdForUTC, query.DateFrom)
		dateTo = utils.ConvertLocalToUTC(profileIdForUTC, query.DateTo)
	}

	limit := request.Limit
	offset := request.Offset

	supplierperformances, total, err := m.SupplierPerformanceRepository.ListAll(dateFrom, dateTo, profileId, providerId, offset, limit)

	for _, supplierperformance := range supplierperformances {
		response = append(response, &model.SupplierPerformance{
			ProfileId:                        supplierperformance.ProfileId,
			DateValueUtc:                     supplierperformance.DateValueUtc,
			ProviderName:                     supplierperformance.ProviderName,
			RoomResDestinationId:             supplierperformance.RoomResDestinationId,
			ExpediaRegionId:                  supplierperformance.ExpediaRegionId,
			State:                            supplierperformance.State,
			Country:                          supplierperformance.Country,
			Type:                             supplierperformance.Type,
			AirportCode:                      supplierperformance.AirportCode,
			Destination:                      supplierperformance.Destination,
			CounterSearch:                    supplierperformance.CounterSearch,
			CounterLead:                      supplierperformance.CounterLead,
			CounterHotel:                     supplierperformance.CounterHotel,
			CounterHotelOta:                  supplierperformance.CounterHotelOta,
			CounterLowestLead:                supplierperformance.CounterLowestLead,
			CounterLeadKpiTotal:              supplierperformance.CounterLeadKpiTotal,
			Kpi:                              supplierperformance.Kpi,
			KpiOta:                           supplierperformance.KpiOta,
			CounterLowestLeadAllProviders:    supplierperformance.CounterLowestLeadAllProviders,
			CounterLowestLeadOtaAllProviders: supplierperformance.CounterLowestLeadOtaAllProviders,
			ProviderLeadApi:                  supplierperformance.ProviderLeadApi,
			ProviderLeadOtaApi:               supplierperformance.ProviderLeadOtaApi,
			LeadLossLess1:                    supplierperformance.LeadLossLess1,
			LeadLoss1To3:                     supplierperformance.LeadLoss1To3,
			LeadLoss3To5:                     supplierperformance.LeadLoss3To5,
			LeadLoss5To10:                    supplierperformance.LeadLoss5To10,
			LeadLossMore10:                   supplierperformance.LeadLossMore10,
			LeadLossLess1Ota:                 supplierperformance.LeadLossLess1Ota,
			LeadLoss1To3Ota:                  supplierperformance.LeadLoss1To3Ota,
			LeadLoss3To5Ota:                  supplierperformance.LeadLoss3To5Ota,
			LeadLoss5To10Ota:                 supplierperformance.LeadLoss5To10Ota,
			LeadLossMore10Ota:                supplierperformance.LeadLossMore10Ota,
		})
	}

	return response, total, err
}

func (m *SupplierPerformanceAction) ExcelSupplierPerformanceReport(name string, request *model.SupplierPerformanceRequest) (error, []byte) {

	providerId := request.ProviderId
	profileId := request.ProfileId
	dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, request.DateFrom)
	dateTo := utils.ConvertLocalToUTC(profileIdForUTC, request.DateTo)

	results, err := m.SupplierPerformanceRepository.ExecuteSupplierPerformanceReport(dateFrom, dateTo, profileId, providerId)
	if err != nil {
		return err, []byte{}
	}

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	colIdx := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z", "AA", "AB", "AC", "AD", "AE", "AF", "AG"}

	reportFile.SetCellValue("Sheet1", "A1", "Profile")
	reportFile.SetCellValue("Sheet1", "B1", "Provider")
	reportFile.SetCellValue("Sheet1", "C1", "RoomResDestinationId")
	reportFile.SetCellValue("Sheet1", "D1", "RegionID")
	reportFile.SetCellValue("Sheet1", "E1", "State")
	reportFile.SetCellValue("Sheet1", "F1", "Country")
	reportFile.SetCellValue("Sheet1", "G1", "Type")
	reportFile.SetCellValue("Sheet1", "H1", "AirportCode")
	reportFile.SetCellValue("Sheet1", "I1", "Destination")
	reportFile.SetCellValue("Sheet1", "J1", "Searches")
	reportFile.SetCellValue("Sheet1", "K1", "Leads")
	reportFile.SetCellValue("Sheet1", "L1", "BestLeads")
	reportFile.SetCellValue("Sheet1", "M1", "LeadsKPI")
	reportFile.SetCellValue("Sheet1", "N1", "KPI")
	reportFile.SetCellValue("Sheet1", "O1", "KPI(OTA)")
	reportFile.SetCellValue("Sheet1", "P1", "Hotels")
	reportFile.SetCellValue("Sheet1", "Q1", "Hotels(OTA)")
	reportFile.SetCellValue("Sheet1", "R1", "BestLeadsAllProviders")
	reportFile.SetCellValue("Sheet1", "S1", "BestLeadsAllProviders(OTA)")
	reportFile.SetCellValue("Sheet1", "T1", "ProviderLead")
	reportFile.SetCellValue("Sheet1", "U1", "ProviderLead(OTA)")
	reportFile.SetCellValue("Sheet1", "V1", "LeadLossLess1")
	reportFile.SetCellValue("Sheet1", "W1", "LeadLoss1To3")
	reportFile.SetCellValue("Sheet1", "X1", "LeadLoss3To5")
	reportFile.SetCellValue("Sheet1", "Y1", "LeadLoss5To10")
	reportFile.SetCellValue("Sheet1", "Z1", "LeadLossMore10")
	reportFile.SetCellValue("Sheet1", "AA1", "LeadLossLess1Ota")
	reportFile.SetCellValue("Sheet1", "AB1", "LeadLoss1To3Ota")
	reportFile.SetCellValue("Sheet1", "AC1", "LeadLoss3To5Ota")
	reportFile.SetCellValue("Sheet1", "AD1", "LeadLoss5To10Ota")
	reportFile.SetCellValue("Sheet1", "AE1", "LeadLossMore10Ota")

	colName := ""
	// values
	for idxRow, resultRow := range results {
		for idxCol := 0; idxCol < len(resultRow); idxCol++ {

			res_int, err := strconv.Atoi(resultRow[idxCol])
			if err != nil {
				res_float, err := strconv.ParseFloat(resultRow[idxCol], 64)
				if err == nil { // float
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellFloat("Sheet1", colName, res_float, 2, 32)

				} else { // string
					if resultRow[idxCol] == "null" {
						resultRow[idxCol] = ""
					}
					colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
					reportFile.SetCellValue("Sheet1", colName, resultRow[idxCol])
				}
			} else { // int
				colName = fmt.Sprintf("%s%d", colIdx[idxCol], idxRow+2)
				reportFile.SetCellInt("Sheet1", colName, res_int)
			}
		}
	}
	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func getProfileName(profileId string) string {
	if profileId == "1" {
		return "AU"
	} else if profileId == "2" {
		return "US"
	} else if profileId == "3" {
		return "NZ"
	} else if profileId == "4" {
		return "IN"
	} else {
		return "-"
	}
}
