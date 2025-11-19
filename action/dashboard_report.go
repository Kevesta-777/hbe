package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type DashboardreportAction struct {
	Context                   *rrcontext.Context
	DashboardReportRepository repository.IDashboardReportRepository
	BookingRepository         repository.IBookingRepository
}

func NewDashboardreportAction(context *rrcontext.Context) *DashboardreportAction {

	return &DashboardreportAction{
		Context:                   context,
		DashboardReportRepository: context.RepositoryFactory.CreateDashbaordReportRepository(),
		BookingRepository:         context.RepositoryFactory.CreateBookingRepository(),
	}
}

func (m *DashboardreportAction) ListAll() []*model.DashboardReport {

	response := []*model.DashboardReport{}

	dashboardreports := m.DashboardReportRepository.ListAll()

	for _, dashboardreport := range dashboardreports {
		response = append(response, &model.DashboardReport{
			Id:           dashboardreport.Id,
			ReportTypeId: dashboardreport.ReportTypeId,
			ReportData: &model.DashboardReportData{
				ReportTypeId: dashboardreport.ReportData.ReportTypeId,
				Cols: func() []*model.DashboardReportColumn {

					cols := []*model.DashboardReportColumn{}

					for _, col := range dashboardreport.ReportData.Cols {
						cols = append(cols, &model.DashboardReportColumn{DisplayName: col.DisplayName})
					}

					return cols
				}(),
				Rows: func() []*model.DashboardReportRow {

					rows := []*model.DashboardReportRow{}

					for _, row := range dashboardreport.ReportData.Rows {
						rows = append(rows, &model.DashboardReportRow{
							Values: func() []string {
								values := []string{}
								for _, value := range row.Values {
									values = append(values, value)
								}
								return values
							}(),
						})
					}

					return rows
				}(),
			},
			ReportName: dashboardreport.ReportName,
			CreatedAt:  dashboardreport.CreatedAt,
			UpdatedAt:  dashboardreport.UpdatedAt,
		})
	}

	return response
}

func (m *DashboardreportAction) GetByType(typeId int) *model.DashboardReport {

	response := &model.DashboardReport{}

	dashboardreport, bRecordNotFound := m.DashboardReportRepository.GetByType(typeId)

	if dashboardreport == nil {
		if !bRecordNotFound {
			return nil
		} else {
			return &model.DashboardReport{
				ReportData: &model.DashboardReportData{
					Cols: func() []*model.DashboardReportColumn {

						cols := []*model.DashboardReportColumn{}

						return cols
					}(),
					Rows: func() []*model.DashboardReportRow {

						rows := []*model.DashboardReportRow{}

						return rows
					}(),
				},
			}
		}
	}

	response.Id = dashboardreport.Id
	response.ReportTypeId = dashboardreport.ReportTypeId
	if dashboardreport.ReportData != nil {
		response.ReportData = &model.DashboardReportData{
			ReportTypeId: dashboardreport.ReportData.ReportTypeId,
			Cols: func() []*model.DashboardReportColumn {

				cols := []*model.DashboardReportColumn{}

				for _, col := range dashboardreport.ReportData.Cols {
					cols = append(cols, &model.DashboardReportColumn{DisplayName: col.DisplayName})
				}

				return cols
			}(),
			Rows: func() []*model.DashboardReportRow {

				rows := []*model.DashboardReportRow{}

				for _, row := range dashboardreport.ReportData.Rows {
					rows = append(rows, &model.DashboardReportRow{
						Values: func() []string {
							values := []string{}
							for _, value := range row.Values {
								values = append(values, value)
							}
							return values
						}(),
					})
				}

				return rows
			}(),
		}
	}
	response.ReportName = dashboardreport.ReportName
	response.CreatedAt = dashboardreport.CreatedAt
	response.UpdatedAt = dashboardreport.UpdatedAt

	return response
}
