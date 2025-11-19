package action

import (
	"encoding/json"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type ReportGeneratorAction struct {
	Context *rrcontext.Context

	ReportRepository repository.IReportRepository
}

func NewReportGeneratorAction(context *rrcontext.Context) *ReportGeneratorAction {
	return &ReportGeneratorAction{
		Context: context,

		ReportRepository: context.RepositoryFactory.CreateReportRepository(),
	}
}

func (m *ReportGeneratorAction) GetReportConfiguration(reportName string) *model.ReportConfiguration {

	var config model.ReportGeneratorConfiguration

	err := json.Unmarshal([]byte(model.ReportConfigurationJson), &config)

	//fmt.Printf("%s", model.ReportConfigurationJson)

	if err != nil {
		panic(err)
	}

	for _, report := range config.Reports {

		if utils.StringsEqualIgnoreCase(report.Name, reportName) {

			return report
		}
	}

	return nil
}

func (m *ReportGeneratorAction) GenerateReport(reportName string, reportProcessor model.IReportProcessor, reportWriter model.IReportWriter) {

	defer reportWriter.Flush()

	reportConfig := m.GetReportConfiguration(reportName)

	//fmt.Println(reportConfig.Query.SqlStatement)

	genericReport := m.ReportRepository.GetReport(reportConfig.Query.SqlStatement)

	if genericReport != nil {
		for i, _ := range genericReport.Rows {

			processedRow := reportProcessor.Process(reportConfig, genericReport, i, genericReport.Rows[i])
			reportWriter.Write(reportConfig, genericReport, i, processedRow)
		}
	}
}

func (m *ReportGeneratorAction) GenerateReportRowBased(reportName string, reportProcessor model.IReportProcessor, reportWriter model.IReportWriter) error {

	defer reportWriter.Flush()

	reportConfig := m.GetReportConfiguration(reportName)

	return m.ReportRepository.GetReportRowBased(
		reportConfig.Query.SqlStatement,
		func(genericReport *repository.GenericReport, rowIndex int, row []interface{}) {

			processedRow := reportProcessor.Process(reportConfig, genericReport, rowIndex, row)
			reportWriter.Write(reportConfig, genericReport, rowIndex, processedRow)
		})
}
