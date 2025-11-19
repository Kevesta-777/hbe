package action

import (
	"fmt"
	"roomres/model"
	"strconv"
	"time"
)

func (m *DashboardreportAction) GetDashboardBookingStatusesReport(request *model.DashboardStatusesReportRequest) *model.DashboardStatusesReport {

	response := &model.DashboardStatusesReport{
		Headers: model.DashboardStatusesReportHeaders,
		Items:   []*model.DashboardStatusesReportItem{},
	}

	profileIds := []int{}

	if request.ProfileId == 0 {

		for _, profile := range m.Context.Profiles {
			profileIds = append(profileIds, profile.Id)
		}
	} else {

		profileIds = append(profileIds, request.ProfileId)
	}

	items := m.BookingRepository.ListDashboardStatusesReportItems(profileIds)

	for _, item := range items {

		reportItem := &model.DashboardStatusesReportItem{
			ProductTypeId: item.ProductTypeId,
			ProductTypeName: model.GetProductName(item.ProductTypeId),
			DateLabel: fmt.Sprintf("%d %s", item.Year, time.Month(item.Month).String()),

			Cols: func() []string {

				cols := []string{}

				cols = append(cols, strconv.Itoa(item.Confirmed))
				cols = append(cols, strconv.Itoa(item.CancelledWithCharges))
				cols = append(cols, strconv.Itoa(item.AgentCancelled))
				cols = append(cols, strconv.Itoa(item.Cancelled))
				cols = append(cols, strconv.Itoa(item.RefundRequestQueue))
				cols = append(cols, strconv.Itoa(item.RefundApprovalFull))
				cols = append(cols, strconv.Itoa(item.RefundApprovalManualZero))
				cols = append(cols, strconv.Itoa(item.RefundApprovalManualNonZero))
				cols = append(cols, strconv.Itoa(item.RefundApprovalFull))

				return cols
			}(),
		}

		response.Items = append(response.Items, reportItem)
	}

	return response
}
