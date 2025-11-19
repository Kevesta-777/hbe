package action

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"roomres/hbemodels"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"
)

// type ValidationResult struct {
// 	Success  bool
// 	Messages []string
// }

type RefundAction struct {
	Context          *rrcontext.Context
	HbeClient        *hbemodels.HbeClient
	HolidayTaxClient *holidaytaxis.HolidayTaxClient

	PaymentAction     *PaymentAction
	RefundRepository  repository.IRefundRepository
	BookingRepository repository.IBookingRepository

	Log utils.ILog
}

func NewRefundAction(context *rrcontext.Context) *RefundAction {

	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &RefundAction{
		Context:           context,
		HbeClient:         hbemodels.NewHbeClientWithDefaults(context),
		HolidayTaxClient:  holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),
		RefundRepository:  context.RepositoryFactory.CreateRefundRepository(),
		BookingRepository: context.RepositoryFactory.CreateBookingRepository(),
		PaymentAction:     NewPaymentAction(context),
	}
}

func (m *RefundAction) GetRefundsByBookingId(id int) []*model.PureRefund {

	refunds := m.RefundRepository.GetRefundsByBookingId(id)
	outPutRefunds := []*model.PureRefund{}

	for _, pureRefund := range refunds {
		newPureRefund := &model.PureRefund{
			Id:          pureRefund.Id,
			BookingId:   pureRefund.BookingId,
			Status:      pureRefund.Status,
			Type:        pureRefund.Type,
			ApproverId:  pureRefund.ApproverId,
			Amount:      pureRefund.Amount,
			PaymentRef:  pureRefund.PaymentRef,
			PaymentType: pureRefund.PaymentType,
			CCProvider:  pureRefund.CCProvider,
			Partial:     pureRefund.Partial,
			CompletedAt: pureRefund.CompletedAt,
			Details:     pureRefund.Details,
			CreatedAt:   pureRefund.CreatedAt,
			UpdatedAt:   pureRefund.UpdatedAt,
			RefundRef:   pureRefund.RefundRef,
		}
		outPutRefunds = append(outPutRefunds, newPureRefund)
	}

	return outPutRefunds
}
func (m *RefundAction) GetRefundById(id int64) *model.PureRefund {

	pureRefund := m.RefundRepository.Get(id)
	newPureRefund := &model.PureRefund{
		Id:          pureRefund.Id,
		BookingId:   pureRefund.BookingId,
		Status:      pureRefund.Status,
		Type:        pureRefund.Type,
		ApproverId:  pureRefund.ApproverId,
		Amount:      pureRefund.Amount,
		PaymentRef:  pureRefund.PaymentRef,
		PaymentType: pureRefund.PaymentType,
		CCProvider:  pureRefund.CCProvider,
		Partial:     pureRefund.Partial,
		CompletedAt: pureRefund.CompletedAt,
		Details:     pureRefund.Details,
		CreatedAt:   pureRefund.CreatedAt,
		UpdatedAt:   pureRefund.UpdatedAt,
	}

	return newPureRefund
}

func (m *RefundAction) GetRefundPage(searchRequest *model.RefundSearch) *model.RefundPage {

	var refundPage model.RefundPage
	searchParam := &repository.RefundSearch{
		Limit:           searchRequest.Limit,
		Offset:          searchRequest.Offset,
		Status:          searchRequest.Status,
		AgencyId:        searchRequest.AgencyId,
		SupplierId:      searchRequest.SupplierId,
		FullyRefundable: searchRequest.FullyRefundable,
		FilterBy:        searchRequest.FilterBy,
		SortBy:          searchRequest.SortBy,
		PaymentMethod:   searchRequest.PaymentMethod,
		BookingStatus:   searchRequest.BookingStatus,
	}
	//result, error := json.Marshal(searchParam)

	resultList, totalCount := m.RefundRepository.GetPageList(searchParam)
	refundPage.Total = totalCount
	refundPage.Offset = searchParam.Offset
	refundPage.PageSize = searchParam.Limit
	refundPage.Refunds = []*model.Refund{}
	refundPage.RefundsForManual = []*model.Refund{}

	if resultList != nil {
		for _, item := range resultList {
			type t_BookingDetail struct {
				CancelPolicy string `json:"cancelPolicies"`
				Notes        string `json:"notes"`
			}
			type t_RefundDetail struct {
				FullyRefundable int `json:"fully_refundable"`
			}

			var t_bookingDetail t_BookingDetail
			var t_refundDetail t_RefundDetail
			json.Unmarshal([]byte(item.BookingDetail), &t_bookingDetail)
			json.Unmarshal([]byte(item.RefundDetail), &t_refundDetail)
			//  if t_refundDetail.FullyRefundable == 1 || searchRequest.Status == -1 {

			supplierInfoFound := false
			supplierInfoStatus := ""
			supplierInfoTotal := ""

			if item.SupplierinfoBookingId.Valid {
				supplierInfoFound = true

				if item.SupplierinfoSupplierStatus.Valid {
					supplierInfoStatus = item.SupplierinfoSupplierStatus.String
				}

				if item.SupplierinfoSupplierTotal.Valid {
					supplierInfoTotal = fmt.Sprintf("%.2f", item.SupplierinfoSupplierTotal.Float64)
				}
			}

			if item.Type == 0 || searchRequest.Status == -1 {
				refundPage.Refunds = append(refundPage.Refunds, &model.Refund{
					RefundId:                   item.RefundId,
					BookingId:                  item.BookingId,
					SupplierConfirmationNumber: item.SupplierConfirmationNumber,
					CheckIn:                    item.CheckIn.Format(utils.LayoutDD_Month_YYYY),
					Agency:                     item.Agency,
					Status:                     item.Status,
					Supplier:                   item.Supplier,
					PaymentMethod:              item.PaymentMethod,
					CCProvider:                 item.CCProvider,
					Partial:                    item.Partial,
					OurCost:                    item.OurCost,
					RRRevenue:                  item.RRRevenue,
					TotalCommission:            item.TotalCommission,
					AgentCommission:            item.AgentCommission,
					RRCommission:               item.RRCommission,
					RRProfit:                   item.RRProfit,
					RefundToProcess:            item.RefundToProcess,
					BookingDetail:              item.BookingDetail,
					BookingDate:                utils.GetLocalCompanyTime(item.BookingDate),
					CancelDate:                 item.CancelDate,
					CurrencyCode:               item.CurrencyCode,
					CancelPolicy:               t_bookingDetail.CancelPolicy,
					Comment:                    utils.RemoveDatetime(utils.PrepareBookingNotes(t_bookingDetail.Notes)),
					ProductTypeId:              item.ProductTypeId,
					ProviderId:                 item.ProviderId,
					SupplierInfoFound:          supplierInfoFound,
					SupplierInfoStatus:         supplierInfoStatus,
					SupplierInfoTotal:          supplierInfoTotal,
					AggregatedStatementTotal:   item.AggregatedStatementTotal,
					AggregatedStatementCount:   item.AggregatedStatementCount,

					RefundBalance: m.GetRefundBalance(item.RRRevenue, item.BookingBalance),
				})
			} else {
				refundPage.RefundsForManual = append(refundPage.RefundsForManual, &model.Refund{
					RefundId:                   item.RefundId,
					BookingId:                  item.BookingId,
					SupplierConfirmationNumber: item.SupplierConfirmationNumber,
					CheckIn:                    item.CheckIn.Format(utils.LayoutDD_Month_YYYY),
					Agency:                     item.Agency,
					Status:                     item.Status,
					Supplier:                   item.Supplier,
					PaymentMethod:              item.PaymentMethod,
					CCProvider:                 item.CCProvider,
					Partial:                    item.Partial,
					OurCost:                    item.OurCost,
					RRRevenue:                  item.RRRevenue,
					TotalCommission:            item.TotalCommission,
					AgentCommission:            item.AgentCommission,
					RRCommission:               item.RRCommission,
					RRProfit:                   item.RRProfit,
					RefundToProcess:            item.RefundToProcess,
					BookingDetail:              item.BookingDetail,
					BookingDate:                utils.GetLocalCompanyTime(item.BookingDate),
					CancelDate:                 item.CancelDate,
					CancelPolicy:               t_bookingDetail.CancelPolicy,
					Comment:                    utils.RemoveDatetime(utils.PrepareBookingNotes(t_bookingDetail.Notes)),
					ProductTypeId:              item.ProductTypeId,
					ProviderId:                 item.ProviderId,
					SupplierInfoFound:          supplierInfoFound,
					SupplierInfoStatus:         supplierInfoStatus,
					SupplierInfoTotal:          supplierInfoTotal,
					AggregatedStatementTotal:   item.AggregatedStatementTotal,
					AggregatedStatementCount:   item.AggregatedStatementCount,

					RefundBalance: m.GetRefundBalance(item.RRRevenue, item.BookingBalance),
				})
			}

		}
	}

	return &refundPage
}

func (m *RefundAction) GetRefundBalance(total string, bookingBalance sql.NullFloat64) float32 {

	if bookingBalance.Valid {
		return float32(bookingBalance.Float64)
	}

	totalNumber, _ := strconv.ParseFloat(total, 64)

	return float32(totalNumber)
}

func (m *RefundAction) CreateOrUpdate(pureRefund *model.PureRefund) *model.PureRefund {

	fmt.Printf(">>>>> refund request ->>>>>  %v \n", *pureRefund)

	newPureRefund := &repository.PureRefund{
		Id:          pureRefund.Id,
		BookingId:   pureRefund.BookingId,
		Type:        pureRefund.Type,
		ApproverId:  0,
		Amount:      pureRefund.Amount,
		PaymentRef:  pureRefund.PaymentRef,
		PaymentType: pureRefund.PaymentType,
		CCProvider:  pureRefund.CCProvider,
		Partial:     pureRefund.Partial,
		CompletedAt: pureRefund.CompletedAt,
		Details:     pureRefund.Details,
		Status:      pureRefund.Status,
	}

	if pureRefund.Id == 0 {
		newPureRefund.Status = -1
		newPureRefund.CreatedAt = time.Now()

	} else {

		// updated refund from type to type

		newPureRefund.CreatedAt = pureRefund.CreatedAt
		newPureRefund.UpdatedAt = time.Now()
	}

	var currentRefund = m.RefundRepository.Get(pureRefund.Id)
	var booking = m.BookingRepository.Get(pureRefund.BookingId)

	if booking.BookingDetails.Balance == nil || booking.Total < booking.GetRefundBalance() {

		booking.BookingDetails.Balance = &booking.Total

		m.BookingRepository.UpdateBookingDetails(
			repository.BookingDetailsUpdateFlagBalance,
			booking.BookingId,
			booking.BookingDetails)
	}

	resultTemp := m.RefundRepository.Save(newPureRefund)

	{
		note := ""
		updated := false

		if currentRefund == nil {
			note = fmt.Sprintf("issued new %s #%d for $%0.2f.",
				utils.GetRefundTypeForNote(newPureRefund.Status, newPureRefund.Type, newPureRefund.Partial),
				resultTemp.Id,
				pureRefund.Amount)

			updated = true

		} else {

			note = fmt.Sprintf("updated Refund #%d", resultTemp.Id)

			if currentRefund.Type != newPureRefund.Type || currentRefund.Status != newPureRefund.Status {
				note = fmt.Sprintf("%s from %s -> %s",
					note,
					utils.GetRefundTypeForNote(currentRefund.Status, currentRefund.Type, currentRefund.Partial),
					utils.GetRefundTypeForNote(newPureRefund.Status, newPureRefund.Type, newPureRefund.Partial),
				)

				updated = true
			}

			if currentRefund.Amount != newPureRefund.Amount {
				note = fmt.Sprintf("%s Amount $%0.2f -> $%0.2f", note, currentRefund.Amount, newPureRefund.Amount)

				updated = true
			}

			if currentRefund.Status == -1 && newPureRefund.Status == 0 {

				if pureRefund.IsRefundable {
					note = fmt.Sprintf("%s - Is fully refundable - Yes", note)
				} else {
					note = fmt.Sprintf("%s - Is fully refundable - No", note)
				}

				if booking.ProviderId == 1 || booking.ProviderId == 18 {

					if pureRefund.AgentCommissionPaid {
						note = fmt.Sprintf("%s - Agent Commission Paid - Yes", note)
					} else {
						note = fmt.Sprintf("%s - Agent Commission Paid - No", note)
					}
				}

				updated = true
			}

		}

		if note != "" && updated {
			m.AddRefundNotes(pureRefund.BookingId, note)
		}
	}

	resultRefund := model.PureRefund{
		Id:          resultTemp.Id,
		BookingId:   resultTemp.BookingId,
		Status:      resultTemp.Status,
		Type:        resultTemp.Type,
		ApproverId:  resultTemp.ApproverId,
		Amount:      resultTemp.Amount,
		PaymentRef:  resultTemp.PaymentRef,
		PaymentType: resultTemp.PaymentType,
		CCProvider:  resultTemp.CCProvider,
		Partial:     resultTemp.Partial,
		CompletedAt: resultTemp.CompletedAt,
		CreatedAt:   resultTemp.CreatedAt,
		UpdatedAt:   resultTemp.UpdatedAt,
		Details:     resultTemp.Details,
	}

	return &resultRefund
}

func (m *RefundAction) ToManualRefund(id int) *model.PureRefund {

	pureRefund := m.RefundRepository.Get(int64(id))

	var tRefundDetails model.RefundDetails
	json.Unmarshal([]byte(pureRefund.Details), &tRefundDetails)
	tRefundDetails.FullyRefundable = 0
	resultStr, err := json.Marshal(tRefundDetails)
	if err != nil {
		fmt.Printf("Refund Details stringify error %s", err)
	}
	pureRefund.Details = resultStr
	pureRefund.Type = 1
	pureRefund.Status = 0

	var currentRefund = m.RefundRepository.Get(pureRefund.Id)

	resultTemp := m.RefundRepository.Save(pureRefund)

	{
		note := fmt.Sprintf("updated Refund #%d", resultTemp.Id)

		if currentRefund.Type != pureRefund.Type || currentRefund.Status != pureRefund.Status {
			note = fmt.Sprintf("%s from %s -> %s",
				note,
				utils.GetRefundTypeForNote(currentRefund.Status, currentRefund.Type, currentRefund.Partial),
				utils.GetRefundTypeForNote(pureRefund.Status, pureRefund.Type, pureRefund.Partial))
		}

		if note != "" {
			m.AddRefundNotes(pureRefund.BookingId, note)
		}
	}

	// updated refund from type to Manual

	resultRefund := model.PureRefund{
		Id:          resultTemp.Id,
		BookingId:   resultTemp.BookingId,
		Status:      resultTemp.Status,
		Type:        resultTemp.Type,
		ApproverId:  resultTemp.ApproverId,
		Amount:      resultTemp.Amount,
		PaymentRef:  resultTemp.PaymentRef,
		PaymentType: resultTemp.PaymentType,
		CCProvider:  resultTemp.CCProvider,
		Partial:     resultTemp.Partial,
		CompletedAt: resultTemp.CompletedAt,
		CreatedAt:   resultTemp.CreatedAt,
		UpdatedAt:   resultTemp.UpdatedAt,
		Details:     resultTemp.Details,
	}

	return &resultRefund
}

func (m *RefundAction) ExecuteRefund(id int64, amount float32) *repository.PureRefund {

	fmt.Println(">>> ExecuteRefund ", id, amount)

	var updatedRefund = m.PaymentAction.StripeOrEnettRefundExecute(id, amount)

	if updatedRefund != nil && updatedRefund.Status == 1 {

		refundTypeMsg := "Fully Refundable"
		if updatedRefund.Partial {
			refundTypeMsg = "Partially Refundable"
		}

		note := fmt.Sprintf("approved %s Cancelled Booking Refund #%d for $%0.2f",
			refundTypeMsg,
			updatedRefund.Id,
			updatedRefund.Amount)

		m.AddRefundNotes(updatedRefund.BookingId, note)
	}

	return updatedRefund
}
