package loyalty

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sort"
	"time"
)

func (m *LoyaltyAction) GetItineraryEarningInfo(itinerary *repository.Itinerary) *repository.LoyaltyEarningInfo {

	itineraryLoyaltyInfo := m.GetItineraryLoyaltyInfo(itinerary)

	return &repository.LoyaltyEarningInfo{
		EarnedPoints:        itineraryLoyaltyInfo.Items[0].LoyaltyPoints,
		PointsToAmountRatio: itineraryLoyaltyInfo.PointsToAmountRatio,
		PromotionId:         itineraryLoyaltyInfo.Items[0].PromotionId,
		PromotionMessage:    itineraryLoyaltyInfo.Items[0].PromotionMessage,
	}
}

func (m *LoyaltyAction) GetItineraryLoyaltyInfo(itinerary *repository.Itinerary) *model.LoyaltyHotelInfo {

	itineraryLoyaltyInfo := &model.LoyaltyHotelInfo{Items: []*model.LoyaltyHotelInfoItem{{}}}

	var addPromoInfo = func(loyaltyHotelInfoItem *model.LoyaltyHotelInfoItem) {

		if itineraryLoyaltyInfo.Items[0].PromotionId == 0 {
			itineraryLoyaltyInfo.Items[0].PromotionId = loyaltyHotelInfoItem.PromotionId
			itineraryLoyaltyInfo.Items[0].PromotionMessage = loyaltyHotelInfoItem.PromotionMessage
		}
	}

	for i, v := range itinerary.Bookings {

		bookingLoyaltyInfo := m.GetBookingLoyaltyInfo(v)

		if len(bookingLoyaltyInfo.Items) == 0 {
			continue
		}

		if i == 0 {
			itineraryLoyaltyInfo.PointsToAmountRatio = bookingLoyaltyInfo.PointsToAmountRatio
			itineraryLoyaltyInfo.PendingLoyaltyPoints = bookingLoyaltyInfo.PendingLoyaltyPoints
			itineraryLoyaltyInfo.AvailableLoyaltyPoints = bookingLoyaltyInfo.AvailableLoyaltyPoints
		}

		itineraryLoyaltyInfo.Items[0].LoyaltyPoints += bookingLoyaltyInfo.Items[0].LoyaltyPoints

		addPromoInfo(bookingLoyaltyInfo.Items[0])
	}

	for i, v := range itinerary.TransferBookings {

		booking := m.BookingRepository.Get(v.Id)

		bookingLoyaltyInfo := m.GetBookingLoyaltyInfo(booking)

		if len(bookingLoyaltyInfo.Items) == 0 {
			continue
		}

		if i == 0 {
			itineraryLoyaltyInfo.PointsToAmountRatio = bookingLoyaltyInfo.PointsToAmountRatio
			itineraryLoyaltyInfo.PendingLoyaltyPoints = bookingLoyaltyInfo.PendingLoyaltyPoints
			itineraryLoyaltyInfo.AvailableLoyaltyPoints = bookingLoyaltyInfo.AvailableLoyaltyPoints
		}

		itineraryLoyaltyInfo.Items[0].LoyaltyPoints += bookingLoyaltyInfo.Items[0].LoyaltyPoints

		addPromoInfo(bookingLoyaltyInfo.Items[0])
	}

	for i, v := range itinerary.AttractionBookings {

		bookingLoyaltyInfo := m.GetBookingLoyaltyInfo(v)

		if len(bookingLoyaltyInfo.Items) == 0 {
			continue
		}

		if i == 0 {
			itineraryLoyaltyInfo.PointsToAmountRatio = bookingLoyaltyInfo.PointsToAmountRatio
			itineraryLoyaltyInfo.PendingLoyaltyPoints = bookingLoyaltyInfo.PendingLoyaltyPoints
			itineraryLoyaltyInfo.AvailableLoyaltyPoints = bookingLoyaltyInfo.AvailableLoyaltyPoints
		}

		itineraryLoyaltyInfo.Items[0].LoyaltyPoints += bookingLoyaltyInfo.Items[0].LoyaltyPoints

		addPromoInfo(bookingLoyaltyInfo.Items[0])
	}

	for i, v := range itinerary.CarRentalBookings {

		bookingLoyaltyInfo := m.GetBookingLoyaltyInfo(v)

		if len(bookingLoyaltyInfo.Items) == 0 {
			continue
		}

		if i == 0 {
			itineraryLoyaltyInfo.PointsToAmountRatio = bookingLoyaltyInfo.PointsToAmountRatio
			itineraryLoyaltyInfo.PendingLoyaltyPoints = bookingLoyaltyInfo.PendingLoyaltyPoints
			itineraryLoyaltyInfo.AvailableLoyaltyPoints = bookingLoyaltyInfo.AvailableLoyaltyPoints
		}

		itineraryLoyaltyInfo.Items[0].LoyaltyPoints += bookingLoyaltyInfo.Items[0].LoyaltyPoints

		addPromoInfo(bookingLoyaltyInfo.Items[0])
	}

	for i, v := range itinerary.MultiTourBookings {

		bookingLoyaltyInfo := m.GetBookingLoyaltyInfo(v)

		if len(bookingLoyaltyInfo.Items) == 0 {
			continue
		}

		if i == 0 {
			itineraryLoyaltyInfo.PointsToAmountRatio = bookingLoyaltyInfo.PointsToAmountRatio
			itineraryLoyaltyInfo.PendingLoyaltyPoints = bookingLoyaltyInfo.PendingLoyaltyPoints
			itineraryLoyaltyInfo.AvailableLoyaltyPoints = bookingLoyaltyInfo.AvailableLoyaltyPoints
		}

		itineraryLoyaltyInfo.Items[0].LoyaltyPoints += bookingLoyaltyInfo.Items[0].LoyaltyPoints

		addPromoInfo(bookingLoyaltyInfo.Items[0])
	}

	return itineraryLoyaltyInfo
}

func (m *LoyaltyAction) GetBookingLoyaltyInfo(booking *repository.Booking) *model.LoyaltyHotelInfo {

	context := &model.EarningContext{}

	context.AgencyId = booking.AgencyId
	context.UserId = booking.UserId
	context.ProfileId = booking.ProfileId
	context.AffiliateProfileId = booking.AffiliateProfileId
	context.ContextDate = utils.GetCurrentLocalCompanyTime()
	context.ProviderId = booking.ProviderId

	if utils.ConvertDateToString2(booking.CheckOut) != "0001-01-01" {
		context.CheckOut = utils.NullTime{
			Time:  booking.CheckOut,
			Valid: true,
		}
	} else {
		context.CheckOut = utils.NullTime{
			Valid: false,
		}
	}

	context.Items = append(context.Items, &model.EarningContextItem{

		HotelId:        booking.HotelId,
		ProviderId:     booking.ProviderId,
		AutocompleteId: 0,
		BookingAmount:  booking.Total,
		Tag:            "",
	})

	return m.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{Context: context})
}

func (m *LoyaltyAction) GetHotelLoyaltyInfo(request *model.LoyaltyHotelRequest) *model.LoyaltyHotelInfo {

	response := &model.LoyaltyHotelInfo{}

	spendInfo := m.GetLoyaltySpendInfo(&model.LoyaltyInfoRequest{

		AgencyId: request.Context.AgencyId,
		UserId:   request.Context.UserId,
	})
	response.PointsToAmountRatio = spendInfo.PointsToAmountRatio
	response.AvailableLoyaltyPoints = spendInfo.AvailablePoints

	request.Context.ContextDate = utils.GetCurrentLocalCompanyTime()

	loyaltyScope := m.GenerateScope(request.Context)
	earningItems := m.CalculateLoyaltyEarning(request.Context, loyaltyScope).Items
	for _, v := range earningItems {

		response.Items = append(response.Items, &model.LoyaltyHotelInfoItem{
			HotelId:          v.ContextItem.HotelId,
			RoomTypeCode:     v.ContextItem.Tag.(string),
			LoyaltyPoints:    v.EarningPoints,
			PromotionId:      v.PromotionId,
			PromotionMessage: v.PromotionMessage,
		})
	}

	return response
}

func (m *LoyaltyAction) EarningContextFromRRContext(rrContext *rrcontext.Context) *model.EarningContext {
	return &model.EarningContext{
		ProfileId:          rrContext.Profile.Id,
		AffiliateProfileId: rrContext.Agency.AffiliateProfileId,
		AgencyId:           rrContext.Agency.Id,
		UserId:             rrContext.User.Id,
		LoyaltyTierLevel:   rrContext.User.LoyaltyTierLevelId,
	}
}

func (m *LoyaltyAction) GetLoyaltySpendInfo(request *model.LoyaltyInfoRequest) *repository.LoyaltySpendInfo {

	loyaltyInfo := m.GetUserLoyaltyInfo(request)

	return &repository.LoyaltySpendInfo{
		PointsToAmountRatio: loyaltyInfo.PointsToAmountRatio,
		AvailablePoints:     loyaltyInfo.LoyaltyPoints,
	}
}

func (m *LoyaltyAction) GetUserLoyaltyInfo(request *model.LoyaltyInfoRequest) *model.LoyaltyInfoResponse {

	currentDate := utils.GetLocalCompanyTime(time.Now().UTC())
	loyaltyExpirationManager := utils.NewLoyaltyExpirationManager(currentDate)

	user := m.UserRepository.Get(request.UserId)

	response := &model.LoyaltyInfoResponse{AgencyId: request.AgencyId,
		UserId:              request.UserId,
		UserTier:            user.LoyaltyTierLevelId,
		LoyaltyPoints:       0.0,
		PointsToAmountRatio: PointsToAmountRatio}

	response.SetLoyaltyActive(m.Context.Agency.IsLoyaltyActive())

	allEarnings := m.GenerateAllEarningsForUserInfo(request.AgencyId, request.UserId)
	//allEarnings := m.GenerateAllEarnings(request.AgencyId, request.UserId)
	availableEarnings := m.FilterAvailableEarnings(allEarnings)

	if request.IncludeDetails {

		response.EarningDetails = &model.EarningDetails{}

		for _, v := range allEarnings.Items {

			response.EarningDetails.Items = append(response.EarningDetails.Items,
				&model.EarningDetailsItem{
					Description: fmt.Sprintf("%.2f  %s", v.Earning.Points,
						v.Earning.CreatedAt.Format(utils.LayoutDD_Month_YYYY))})
		}
	}

	for _, v := range availableEarnings.Items {

		if v.Earning.Status == repository.LoyaltyEarningStatusActive {
			response.LoyaltyPoints += v.AvailablePoints

			if v.AvailablePoints > 0 {

				if response.LatestExpirationDate.Before(v.Earning.ExpireAt) {
					response.LatestExpirationDate = v.Earning.ExpireAt
				}

				expiringThisWeek, expiringNextWeek, expiringThisMonth, expiringNextMonth, expiringNext30Days :=
					loyaltyExpirationManager.CalculateExpiringPoints(v.Earning.ExpireAt, v.AvailablePoints)

				response.PointsExpiringThisWeek += expiringThisWeek
				response.PointsExpiringNextWeek += expiringNextWeek
				response.PointsExpiringThisMonth += expiringThisMonth
				response.PointsExpiringNextMonth += expiringNextMonth
				response.PointsExpiringNext30Days += expiringNext30Days
			}

			if v.Earning.ObjectType == repository.LoyaltyEarningObjectTypeBooking && v.Earning.ObjectId == 0 {
				response.BonusPoints += v.AvailablePoints
			}

			if v.Earning.ObjectType == repository.LoyaltyEarningObjectTypeBonus {
				response.BonusPoints += v.AvailablePoints
			}

			if v.Earning.ObjectType == repository.LoyaltyEarningObjectTypeRelocation {
				response.RelocationPoints += v.AvailablePoints
			}

		} else if v.Earning.Status == repository.LoyaltyEarningStatusPending {

			response.PendingLoyaltyPoints += v.AvailablePoints
		}

	}

	return response
}

func (m *LoyaltyAction) GenerateAvailableEarnings(agencyId, userId int) *model.AvailableEarnings {

	allEarnings := m.GenerateAllEarnings(agencyId, userId)
	availableEarnings := m.FilterAvailableEarnings(allEarnings)

	return availableEarnings
}

func (m *LoyaltyAction) FilterAvailableEarnings(allEarnings *model.AvailableEarnings) *model.AvailableEarnings {

	availableEarnings := &model.AvailableEarnings{}

	now := utils.GetLocalCompanyTime(time.Now().UTC())
	for _, v := range allEarnings.Items {

		if !(v.Earning.Status == repository.LoyaltyEarningStatusActive || v.Earning.Status == repository.LoyaltyEarningStatusPending) {
			continue
		}

		if now.After(v.Earning.ExpireAt) {

			// all expired
			v.AvailablePoints = 0
		}

		if v.AvailablePoints > 0 {
			availableEarnings.Items = append(availableEarnings.Items, v)
		}
	}

	return availableEarnings
}

func (m *LoyaltyAction) GenerateAllEarnings(agencyId, userId int) *model.AvailableEarnings {

	userTransactions := m.UserTransactionRepository.ListByUserAndTransactionType(
		agencyId,
		userId,
		[]int{int(repository.UserTransactionTypeLoyaltyPayment)},
		[]int{int(repository.UserTransactionStatusActive)})

	/*
		userTransactions := m.UserTransactionRepository.ListByUserAndTransactionTypeAndBookingStatus(
			agencyId,
			userId,
			[]int{int(repository.UserTransactionTypeLoyaltyPayment)},
			[]int{int(repository.UserTransactionStatusActive)},
			[]int{int(repository.BookingStatusConfirmed)})
	*/

	//loyaltyEarnings := m.LoyaltyEarningRepository.ListByUserId(agencyId, userId)

	loyaltyEarnings := m.LoyaltyEarningRepository.ListByUserIdAndBookingStatus(
		agencyId,
		userId,
		[]int{int(repository.LoyaltyEarningStatusPending), int(repository.LoyaltyEarningStatusActive)},
		[]int{repository.BookingStatusConfirmed, repository.BookingStatusCancelledWithCharges, repository.BookingStatusCancelled})

	loyaltyEarningsMap := map[int]*model.AvailableEarning{}
	for _, v := range loyaltyEarnings {
		loyaltyEarningsMap[v.Id] = &model.AvailableEarning{Earning: v, AvailablePoints: v.Points}
	}

	for _, v := range userTransactions {

		for _, v1 := range v.UserTransactionDetails.LoyaltyTransactionDetails.LoyaltyPayments {

			//fmt.Printf("LE %d %d \n", v.Id, v1.LoyaltyEarningId)

			loyaltyEarningsMap[v1.LoyaltyEarningId].AvailablePoints -= v1.Points
		}
	}

	availableEarnings := &model.AvailableEarnings{}

	for _, v := range loyaltyEarningsMap {

		availableEarnings.Items = append(availableEarnings.Items, v)
	}

	sort.Slice(availableEarnings.Items, func(i, j int) bool {
		return availableEarnings.Items[i].Earning.ExpireAt.Before(
			availableEarnings.Items[j].Earning.ExpireAt,
		)
	})

	return availableEarnings
}

// same as GenerateAllEarnings but not repository.BookingStatusCancelled
func (m *LoyaltyAction) GenerateAllEarningsForUserInfo(agencyId, userId int) *model.AvailableEarnings {

	userTransactions := m.UserTransactionRepository.ListByUserAndTransactionType(
		agencyId,
		userId,
		[]int{int(repository.UserTransactionTypeLoyaltyPayment)},
		[]int{int(repository.UserTransactionStatusActive)})

	loyaltyEarnings := m.LoyaltyEarningRepository.ListForUserInfo(
		agencyId,
		userId,
		[]int{int(repository.LoyaltyEarningStatusPending), int(repository.LoyaltyEarningStatusActive)},
		[]int{repository.BookingStatusConfirmed, repository.BookingStatusCancelledWithCharges, repository.BookingStatusCancelled})

	loyaltyEarningsMap := map[int]*model.AvailableEarning{}
	for _, v := range loyaltyEarnings {

		// pending points cancelled booking
		if v.Status == repository.LoyaltyEarningStatusPending &&
			v.BookingStatus.Valid &&
			(v.BookingStatus.Int64 == int64(repository.BookingStatusCancelled) ||
				v.BookingStatus.Int64 == int64(repository.BookingStatusCancelledWithCharges)) {

			continue
		}

		loyaltyEarningsMap[v.Id] = &model.AvailableEarning{Earning: &v.LoyaltyEarning, AvailablePoints: v.Points}

		//fmt.Printf("LE ALL %d %d \n", v.Id, loyaltyEarningsMap[v.Id].Earning.Status)
	}

	for _, v := range userTransactions {

		for _, v1 := range v.UserTransactionDetails.LoyaltyTransactionDetails.LoyaltyPayments {

			//fmt.Printf("LE %d %d \n", v.Id, v1.LoyaltyEarningId)

			loyaltyEarningsMap[v1.LoyaltyEarningId].AvailablePoints -= v1.Points
		}
	}

	availableEarnings := &model.AvailableEarnings{}

	for _, v := range loyaltyEarningsMap {

		availableEarnings.Items = append(availableEarnings.Items, v)
	}

	sort.Slice(availableEarnings.Items, func(i, j int) bool {
		return availableEarnings.Items[i].Earning.ExpireAt.Before(
			availableEarnings.Items[j].Earning.ExpireAt,
		)
	})

	return availableEarnings
}
