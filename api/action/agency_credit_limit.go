package action

import (
	"fmt"
	. "roomres/api/model"

	"github.com/xuri/excelize/v2"
	//rrcontext "roomres/rrcontext"
)

func (m *AgencyAction) UpdateAgencyPaymentDetail(agencyPaymentDetail *AgencyPaymentDetail) error {

	updatingData := &AgencyForWritePaymentDetail{
		Id:               agencyPaymentDetail.AgencyId,
		CreditLimit:      agencyPaymentDetail.PoaLimit,
		CreditDeferLimit: agencyPaymentDetail.CreditDeferredLimit,
	}
	err := m.AgencyRepository.UpdateAgencyPaymentDetail(updatingData)
	return err

}

func (m *AgencyAction) GenerateReports(profileId string) (error, []byte) {
	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header
	reportFile.SetCellValue("Sheet1", "A1", "AgencyID")
	reportFile.SetCellValue("Sheet1", "B1", "Agency Name")
	reportFile.SetCellValue("Sheet1", "C1", "Credit Limit")
	reportFile.SetCellValue("Sheet1", "D1", "Credit BNPL Limit")
	reportFile.SetCellValue("Sheet1", "E1", "BNPL Total")
	reportFile.SetCellValue("Sheet1", "F1", "BNPL Expeida Total")
	reportFile.SetCellValue("Sheet1", "G1", "Poa Invoice Total")
	reportFile.SetCellValue("Sheet1", "H1", "Poa NRF Invoice Total")
	reportFile.SetCellValue("Sheet1", "I1", "Poa Future Total")
	reportFile.SetCellValue("Sheet1", "J1", "Poa NRF Future Total")
	reportFile.MergeCell("Sheet1", "A2", "B2")
	results := m.GetCreditLimitReport(profileId)

	if len(results) > 0 {
		lastRow := results[len(results)-1]
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "A", 2), "Grand Total:")
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "C", 2), "-")
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "D", 2), "-")
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "E", 2), lastRow.DeferredTotal)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "F", 2), lastRow.DeferredExpediaTotal)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "G", 2), lastRow.PoaInvoiceTotal)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "H", 2), lastRow.PoaInvoiceNrfTotal)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "I", 2), lastRow.PoaFutureTotal)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "J", 2), lastRow.PoaNrfFutureTotal)
	}

	// values
	for idxRow, resultRow := range results {
		if idxRow < len(results)-1 {
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "A", idxRow+3), resultRow.Id)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "B", idxRow+3), resultRow.Name)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "C", idxRow+3), resultRow.CreditLimit)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "D", idxRow+3), resultRow.CreditDeferLimit)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "E", idxRow+3), resultRow.DeferredTotal)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "F", idxRow+3), resultRow.DeferredExpediaTotal)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "G", idxRow+3), resultRow.PoaInvoiceTotal)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "H", idxRow+3), resultRow.PoaInvoiceNrfTotal)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "I", idxRow+3), resultRow.PoaFutureTotal)
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "J", idxRow+3), resultRow.PoaNrfFutureTotal)
		}

	}
	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()

}

func (m *AgencyAction) GetCreditLimitReport(profileId string) []*CreditLimitReportRecord {

	result := m.AgencyRepository.GetCreditLimitReport(profileId)
	var reports = []*CreditLimitReportRecord{}
	DeferredTotalSum := float32(0)
	DeferredExpediaTotalSum := float32(0)
	PoaInvoiceTotalSum := float32(0)
	PoaInvoiceNrfTotalSum := float32(0)
	PoaFutureTotalSum := float32(0)
	PoaNrfFutureTotalSum := float32(0)
	for _, dbItem := range result {
		agency := &CreditLimitReportRecord{
			Id:                   dbItem.Id,
			Name:                 dbItem.Name,
			DeferredTotal:        dbItem.DeferredTotal,
			DeferredExpediaTotal: dbItem.DeferredExpediaTotal,
			PoaInvoiceTotal:      dbItem.PoaInvoiceTotal,
			PoaInvoiceNrfTotal:   dbItem.PoaInvoiceNrfTotal,
			PoaFutureTotal:       dbItem.PoaFutureTotal,
			PoaNrfFutureTotal:    dbItem.PoaNrfFutureTotal,
			CreditLimit:          dbItem.CreditLimit,
			CreditDeferLimit:     dbItem.CreditDeferLimit,
		}
		testSum := dbItem.DeferredTotal + dbItem.DeferredExpediaTotal + dbItem.PoaInvoiceTotal + dbItem.PoaInvoiceNrfTotal + dbItem.PoaFutureTotal + dbItem.PoaNrfFutureTotal + dbItem.CreditLimit + dbItem.CreditDeferLimit
		if testSum > 0 {
			reports = append(reports, agency)
			DeferredTotalSum = DeferredTotalSum + dbItem.DeferredTotal
			DeferredExpediaTotalSum = DeferredExpediaTotalSum + dbItem.DeferredExpediaTotal
			PoaInvoiceTotalSum = PoaInvoiceTotalSum + dbItem.PoaInvoiceTotal
			PoaInvoiceNrfTotalSum = PoaInvoiceNrfTotalSum + dbItem.PoaInvoiceNrfTotal
			PoaFutureTotalSum = PoaFutureTotalSum + dbItem.PoaFutureTotal
			PoaNrfFutureTotalSum = PoaNrfFutureTotalSum + dbItem.PoaNrfFutureTotal
		}

	}
	grand := &CreditLimitReportRecord{
		Id:                   0,
		Name:                 "grand",
		DeferredTotal:        DeferredTotalSum,
		DeferredExpediaTotal: DeferredExpediaTotalSum,
		PoaInvoiceTotal:      PoaInvoiceTotalSum,
		PoaInvoiceNrfTotal:   PoaInvoiceNrfTotalSum,
		PoaFutureTotal:       PoaFutureTotalSum,
		PoaNrfFutureTotal:    PoaNrfFutureTotalSum,
		CreditLimit:          0,
		CreditDeferLimit:     0,
	}
	reports = append(reports, grand)
	return reports
}

func (m *AgencyAction) GetAgencyPaymentDetail(agencyPaymentDetail *AgencyPaymentDetail) error {
	agency, err := m.AgencyRepository.Find(agencyPaymentDetail.AgencyId)
	agency.CreditLimit = agencyPaymentDetail.PoaLimit

	if err != nil {
		return err
	}
	return nil
}
