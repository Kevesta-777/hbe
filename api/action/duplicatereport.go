package action

import (
	"fmt"

	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type DuplicateReportAction struct {
	Context                   echo.Context
	DuplicateReportRepository *repository.DuplicateReportRepository
	ReportRepository          *repository.ReportRepository
}

func NewDuplicateReportAction(context echo.Context) *DuplicateReportAction {
	return &DuplicateReportAction{
		Context:                   context,
		DuplicateReportRepository: repository.NewDuplicateReportRepository(context.Get("db").(*gorm.DB)),
		ReportRepository:          repository.NewReportRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *DuplicateReportAction) GetDuplicateReports(searchItem *DuplicateReportSearch) ([]*DuplicateReport, int, error) {
	duplicateReports := []*DuplicateReport{}

	reports, totalCount, err := m.DuplicateReportRepository.FindDuplicateReports(searchItem)
	fmt.Println(totalCount)
	tempReports := []*DuplicateReport{}
	currentGroupId := -1
	for _, report := range reports {
		if currentGroupId != -1 && currentGroupId != report.OrderId {
			if len(tempReports) > 0 {
				tempGroup := []*DuplicateReport{}
				oldTime := tempReports[0].CreatedAt.Unix()
				for _, tempReport := range tempReports {
					if tempReport.CreatedAt.Unix()-oldTime >= 24*3600 {
						if len(tempGroup) > 1 {
							for _, temp := range tempGroup {
								duplicateReports = append(duplicateReports, temp)
							}
						}
						tempGroup = []*DuplicateReport{}
					}
					oldTime = tempReport.CreatedAt.Unix()
					tempGroup = append(tempGroup, tempReport)
				}
				if len(tempGroup) > 1 {
					for _, temp := range tempGroup {
						duplicateReports = append(duplicateReports, temp)
					}
				}
				tempGroup = []*DuplicateReport{}
			}
			tempReports = []*DuplicateReport{}
		}
		currentGroupId = report.OrderId
		tempReports = append(tempReports, report)
	}

	if len(tempReports) > 0 {
		tempGroup := []*DuplicateReport{}
		oldTime := tempReports[0].CreatedAt.Unix()
		for _, tempReport := range tempReports {
			if tempReport.CreatedAt.Unix()-oldTime >= 24*3600 {
				if len(tempGroup) > 1 {
					for _, temp := range tempGroup {
						duplicateReports = append(duplicateReports, temp)
					}
				}
				tempGroup = []*DuplicateReport{}
			}
			oldTime = tempReport.CreatedAt.Unix()
			tempGroup = append(tempGroup, tempReport)
		}
		if len(tempGroup) > 1 {
			for _, temp := range tempGroup {
				duplicateReports = append(duplicateReports, temp)
			}
		}
	}

	return duplicateReports, len(duplicateReports), err
}
