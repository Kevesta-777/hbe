package action

import (
	"encoding/json"
	"fmt"
	"roomres/action/deferred"
	apiutils "roomres/api/utils"
	"roomres/model"
	"roomres/repository"
	"strings"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) GetReportPage(searchRequest *model.ItineraryReportSearch) *model.ItineraryReportPage {
	var reportPage model.ItineraryReportPage

	searchParam := &repository.ItineraryReportSearch{
		QueryList: &repository.ItineraryReportRequest{
			AgencyId:   searchRequest.QueryList.AgencyId,
			Status:     searchRequest.QueryList.Status,
			NameFilter: searchRequest.QueryList.NameFilter,
			CodeFilter: searchRequest.QueryList.CodeFilter,
			DateFrom:   searchRequest.QueryList.DateFrom,
			DateTo:     searchRequest.QueryList.DateTo,
			CloneOnly:  searchRequest.QueryList.CloneOnly,
			ParentOnly: searchRequest.QueryList.ParentOnly,
		},
		Limit:  searchRequest.Limit,
		Offset: searchRequest.Offset,
	}

	resultList, totalCount := m.ItineraryReportRepository.GetPageList(searchParam)

	reportPage.Total = totalCount
	reportPage.Offset = searchParam.Offset
	reportPage.PageSize = searchParam.Limit
	reportPage.Itineraries = []*model.ItineraryReport{}

	if resultList != nil {
		for _, item := range resultList {
			reportPage.Itineraries = append(reportPage.Itineraries, &model.ItineraryReport{
				Id: item.Id,

				UserId:   item.UserId,
				UserName: item.UserName,

				AgencyId:   item.AgencyId,
				ProfileId:  item.ProfileId,
				AgencyName: item.AgencyName,

				Name: item.Name,
				Code: item.Code,

				Status: item.Status,

				CreatedAt: item.CreatedAt,
				UpdatedAt: item.UpdatedAt,

				PaidAt: item.PaidAt.Time,
				HoldAt: item.HoldAt.Time,

				NumHotels:  item.NumHotels,
				HotelNames: item.HotelNames,

				PaymentRef:        item.PaymentRef,
				TotalChargeAmount: item.TotalChargeAmount,
			})
		}
	}

	return &reportPage
}

func (m *ItineraryAction) GetItineraryReport(id int) *model.ItineraryReportDetail {
	itinerary := m.LoadItineraryByStatus(id, []int{
		repository.BookingStatusNew,
		repository.BookingStatusConfirmed,
		repository.BookingStatusCancelled,
		repository.BookingStatusSupplierRequestCancellation,
		repository.BookingStatusAgentRequestCancellation,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryDeleted,
		repository.BookingStatusItineraryDraftUnavailable,
		repository.BookingStatusItineraryDraftExpired,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryHoldNew,
		repository.BookingStatusItineraryHoldCancel,
		repository.BookingStatusItineraryHoldPending,
		repository.BookingStatusItineraryHoldFailed,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryDeferredNew,
		repository.BookingStatusItineraryTemplate,
		repository.BookingStatusItineraryCustomerSelectedDates,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
	})

	From(itinerary.Bookings).Sort(func(i interface{}, j interface{}) bool {

		booking1 := i.(*repository.Booking)
		booking2 := j.(*repository.Booking)

		return booking1.CheckIn.Before(booking2.CheckIn)

	}).ToSlice(&itinerary.Bookings)

	//m.PopulateItineraryInfo(itinerary, itinerary.Bookings)

	if m.Context.Agency.IsLoyaltyActive() {

		itinerary.LoyaltySpendInfo = m.LoyaltyAction.GetLoyaltySpendInfo(&model.LoyaltyInfoRequest{

			AgencyId: itinerary.AgencyId,
			UserId:   itinerary.UserId,
		})

		itinerary.LoyaltyEarningInfo = m.LoyaltyAction.GetItineraryEarningInfo(itinerary)
	}

	if len(itinerary.Bookings) > 0 || len(itinerary.TransferBookings) > 0 || len(itinerary.AttractionBookings) > 0 || len(itinerary.CarRentalBookings) > 0 || len(itinerary.MultiTourBookings) > 0 {
		deadLine := itinerary.CancellationDeadline

		if deadLine.Valid && len(itinerary.MultiTourBookings) > 0 {
			deadLine.Time.AddDate(0, 0, MULTITOUR_DEPOSIT_DAYS)
		}

		itinerary.AllowBookHold = m.AllowBookHoldNull(deadLine)
		itinerary.AllowDefer = deferred.AllowDeferNull(itinerary.CancellationDeadline, m.Context.Agency.DeferDays)
		itinerary.DeferPaymentDate = deferred.DeferPaymentDate(itinerary.CancellationDeadline, m.Context.Agency.DeferDays)
	}

	paymentMethods := []string{}
	paymentStatus := repository.PaymentStatusUncaptured
	if len(itinerary.Bookings) > 0 {

		for _, booking := range itinerary.Bookings {
			m.PrepareBookingForAdmin(booking)

			if booking.PaymentType != "" {
				paymentMethods = append(paymentMethods, booking.PaymentType)
			}

			if booking.PaymentStatus == repository.PaymentStatusSuccessed {
				paymentStatus = repository.PaymentStatusSuccessed
			}
		}
	}

	for _, transfer := range itinerary.TransferBookings {
		m.PrepareTransferBooking(transfer)
		if transfer.PaymentType != "" {
			paymentMethods = append(paymentMethods, transfer.PaymentType)
		}

		if paymentStatus == repository.PaymentStatusUncaptured {
			booking := m.BookingRepository.Get(transfer.Id)
			if booking.PaymentStatus == repository.PaymentStatusSuccessed {
				paymentStatus = repository.PaymentStatusSuccessed
			}
		}
	}

	for _, booking := range itinerary.AttractionBookings {
		m.PrepareAttractionBookingForAdmin(booking)
		if booking.PaymentType != "" {
			paymentMethods = append(paymentMethods, booking.PaymentType)
		}

		if booking.PaymentStatus == repository.PaymentStatusSuccessed {
			paymentStatus = repository.PaymentStatusSuccessed
		}
	}

	for _, booking := range itinerary.CarRentalBookings {
		m.PrepareCarRentalBookingForAdmin(booking)
		if booking.PaymentType != "" {
			paymentMethods = append(paymentMethods, booking.PaymentType)
		}

		if booking.PaymentStatus == repository.PaymentStatusSuccessed {
			paymentStatus = repository.PaymentStatusSuccessed
		}
	}

	for _, booking := range itinerary.MultiTourBookings {
		m.PrepareMultiTourBookingForAdmin(booking)
		if booking.PaymentType != "" {
			paymentMethods = append(paymentMethods, booking.PaymentType)
		}

		if booking.PaymentStatus == repository.PaymentStatusSuccessed {
			paymentStatus = repository.PaymentStatusSuccessed
		}
	}

	itinerary.PaymentMethods = paymentMethods //m.PaymentAction.ListPaymentMethodCodes(m.Context.Agency.Id, m.Context.User.Id)

	itinerary.PayDeadline = m.CalculatePayDeadline(itinerary.ProfileId, itinerary.HoldAt)

	itinerary.SortBookings()

	itineraryReportDetail := MapItineraryToItineraryReportDetail(itinerary)
	itineraryReportDetail.PaymentStatus = paymentStatus

	if itineraryReportDetail.UserId > 0 {
		itineraryReportDetail.UserName = m.UserRepository.Get(itineraryReportDetail.UserId).FirstName + " " + m.UserRepository.Get(itineraryReportDetail.UserId).LastName
	}
	if itineraryReportDetail.AgencyId > 0 {
		itineraryReportDetail.AgencyName = m.AgencyRepository.Get(itineraryReportDetail.AgencyId).Name
	}

	//parent itineraries and children itineraries
	if itineraryReportDetail.OriginalItineraryId.Valid {
		itineraryReportDetail.ParentItineraries = m.ItineraryReportRepository.GetParentItineraryList(int(itineraryReportDetail.OriginalItineraryId.Int64))
	}
	itineraryReportDetail.ChildrenItineraries = m.ItineraryReportRepository.GetChildrenItineraryList(itineraryReportDetail.Id)

	itineraryRange := m.ItineraryRangeRepository.GetByItinerary(itinerary.Id)
	if itineraryRange != nil {
		itineraryRangeDb, err := model.NewItineraryRangeDb(itineraryRange)
		if err == nil {
			availability := itineraryRangeDb.Avaialbility
			bookingIds := []int{}
			bookingTypeMap := map[int]int{}

			if availability != nil {
				for _, rangeItem := range availability.Range {
					for key, _ := range rangeItem.Bookings {
						bookingIds = append(bookingIds, key)
					}
					break
				}
				fmt.Println("bookingIds", bookingIds, len(bookingIds))
				//get booking types from booking ids
				bookings := m.BookingRepository.GetBookings(bookingIds)
				for _, booking := range bookings {
					bookingTypeMap[booking.BookingId] = booking.ProductTypeId
				}
			}

			itineraryReportDetail.ItineraryRange = &model.ItineraryRange{
				Id:             itineraryRange.Id,
				AgencyId:       itineraryRange.AgencyId,
				UserId:         itineraryRange.UserId,
				ItineraryId:    itineraryRange.ItineraryId,
				RangeDays:      itineraryRange.RangeDays,
				StartDate:      itineraryRange.StartDate.Format("2006-01-02"),
				Availability:   availability,
				Frequency:      itineraryRange.Frequency,
				Enabled:        itineraryRange.Enabled,
				BookingTypeMap: bookingTypeMap,
			}
		}
	}

	if itineraryReportDetail.PaymentRef != "" && strings.Index(itineraryReportDetail.PaymentRef, "ch_") == 0 {
		profile := m.ProfileRepository.Get(itineraryReportDetail.ProfileId, true)
		stripeApiKey := profile.GetVariableValueOrEmpty(repository.StripeApiKeyEnum)

		stripeInfo, err := apiutils.GetStripeInfo(itineraryReportDetail.PaymentRef, stripeApiKey)

		if err != nil {
			itineraryReportDetail.StripeInfoMessage = "unable to retrieve"
		} else {
			if stripeInfo.AmountRefunded > 0 {
				if stripeInfo.AmountRefunded == stripeInfo.Amount {
					itineraryReportDetail.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Fully Refunded", float32(stripeInfo.Amount)/100.0)
				} else {
					itineraryReportDetail.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Partially Refunded", float32(stripeInfo.Amount-stripeInfo.AmountRefunded)/100.0)
				}
			} else if stripeInfo.Captured {
				itineraryReportDetail.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Captured", float32(stripeInfo.AmountCaptured)/100.0)
			} else {
				itineraryReportDetail.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Not Captured", float32(stripeInfo.Amount)/100.0)
			}
		}
	}

	return itineraryReportDetail
}

func MapItineraryToItineraryReportDetail(itinerary *repository.Itinerary) *model.ItineraryReportDetail {
	var templateAccessDetail model.TemplateAccessDetail
	fmt.Println("itinerary.TemplateAccessDetail", itinerary.TemplateAccessDetail)
	if itinerary.TemplateAccessDetail.Valid {
		json.Unmarshal([]byte(itinerary.TemplateAccessDetail.String), &templateAccessDetail)
	}
	return &model.ItineraryReportDetail{
		Id: itinerary.Id,

		UserId:    itinerary.UserId,
		AgencyId:  itinerary.AgencyId,
		ProfileId: itinerary.ProfileId,

		Name: itinerary.Name,
		Code: itinerary.Code,

		Status: itinerary.Status,

		DetailsJson: itinerary.DetailsJson,

		ItineraryDetails: itinerary.ItineraryDetails,

		AllBookings: itinerary.AllBookings,

		CreatedAt: itinerary.CreatedAt,
		UpdatedAt: itinerary.UpdatedAt,

		PaidAt: itinerary.PaidAt,
		HoldAt: itinerary.HoldAt,

		PayDeadline: itinerary.PayDeadline,

		FirstCheckIn: itinerary.FirstCheckIn,
		LastCheckIn:  itinerary.LastCheckIn,

		CancellationDeadline: itinerary.CancellationDeadline,

		AllowBookHold:    itinerary.AllowBookHold,
		AllowDefer:       itinerary.AllowDefer,
		DeferPaymentDate: itinerary.DeferPaymentDate,

		NumHotels:  itinerary.NumHotels,
		HotelNames: itinerary.HotelNames,

		PaymentRef: itinerary.PaymentRef,
		// PaymentStatus:     itinerary.PaymentStatus,
		TotalChargeAmount: itinerary.TotalChargeAmount,

		PaymentMethods:  itinerary.PaymentMethods,
		ProfileCurrency: itinerary.ProfileCurrency,

		LoyaltySpendInfo:   itinerary.LoyaltySpendInfo,
		LoyaltyEarningInfo: itinerary.LoyaltyEarningInfo,

		OriginalItineraryId:  itinerary.OriginalItineraryId,
		TemplateAccessType:   itinerary.TemplateAccessType,
		TemplateAccessDetail: &templateAccessDetail,
	}
}
