package loyalty

import (
	"fmt"
	"roomres/model"
	"roomres/model/loyalty"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *LoyaltyAction) GeneratePointsActivityAndBalanceHistory(request *loyalty.DashboardRequest) (pointsActivity *loyalty.PointsActivity, balanceHistory *loyalty.BalanceHistory) {

	pointsActivity = &loyalty.PointsActivity{}

	earnings := m.LoyaltyEarningRepository.ListBookingEarnings(request.AgencyId, request.UserId)

	// user := m.UserRepository.Get(request.UserId)
	// agency := m.AgencyRepository.Get(request.AgencyId)
	// var tierLevel = m.LoyaltyTierRepository.ListByProfileAndAgencyAndTierLevel(agency.ProfileId, agency.Id, user.LoyaltyTierLevelId, 0)

	for _, v := range earnings {

		pointsActivity.Items = append(pointsActivity.Items, &loyalty.PointActivityItem{
			BookingId: func() string {

				if v.ObjectId > 0 {
					return fmt.Sprintf("%d", v.ObjectId)
				}

				if v.ObjectType == repository.LoyaltyEarningObjectTypeBonus &&
					v.EarningMessage.Valid && v.EarningMessage.String != "" {
					return v.EarningMessage.String
				}

				if v.ObjectType == repository.LoyaltyEarningObjectTypeRelocation {
					if v.EarningMessage.Valid && v.EarningMessage.String != "" {
						return v.EarningMessage.String
					}

					return "Relocation"
				}

				return "Bonus"
			}(),

			CustomerName: fmt.Sprintf("%s", v.CustomerName),

			HotelName: func() string {

				if v.ProductTypeId.Valid {

					productTypeId := int(v.ProductTypeId.Int64)

					if productTypeId == repository.ProductTypeIdTransfer {
						return "Transfer"
					}

					if productTypeId == repository.ProductTypeIdAttraction {
						return "Attraction"
					}

					if productTypeId == repository.ProductTypeIdCarRental {
						return "CarHire"
					}
				}

				return v.HotelName
			}(),
			BookingDate: func() string {

				if v.PaidAt.Valid {

					return utils.GetLocalProfileTime(request.AgencyId, v.PaidAt.Time).Format(utils.LayoutDD_Month_YYYY)
				}

				return "-"
			}(),

			CheckIn: func() string {

				if v.CheckIn.Valid {

					return v.CheckIn.Time.Format(utils.LayoutDDMMYYYY)
				}

				return "-"
			}(),

			CheckOut: func() string {

				if v.CheckOut.Valid {

					return v.CheckOut.Time.Format(utils.LayoutDD_Month_YYYY)
				}

				return "-"
			}(),

			Total: v.BookingTotal,

			EarnedPointsAmount: v.Points,
			Status: func() string {

				if v.Status == repository.LoyaltyEarningStatusActive {

					if v.ExpireAt.After(time.Now().UTC()) {
						return "Live"
					} else if time.Now().UTC().After(v.ExpireAt) {
						return "Expired"
					}
				} else if v.Status == repository.LoyaltyEarningStatusPending && (v.BookingStatus == 5 || v.BookingStatus == 109) {
					if v.ExpireAt.After(time.Now().UTC()) {
						return "Pending"
					}
				}
				return "No"
			}(),
			StatusComment: func() string {
				if v.Status == repository.LoyaltyEarningStatusActive {

					if v.ExpireAt.After(time.Now().UTC()) {
						return fmt.Sprintf("Exp. (%s)", v.ExpireAt.Format(utils.LayoutDD_Month_YYYY))
					} else if time.Now().UTC().After(v.ExpireAt) {
						return fmt.Sprintf("Exp. (%s)", v.ExpireAt.Format(utils.LayoutDD_Month_YYYY))
					}
				} else if v.Status == repository.LoyaltyEarningStatusPending && (v.BookingStatus == 5 || v.BookingStatus == 109) {
					if v.ExpireAt.After(time.Now().UTC()) {
						return fmt.Sprintf("Live on (%s)", v.CheckOut.Time.Format(utils.LayoutDD_Month_YYYY))
					}
				}
				return ""
			}(),

			CreatedAt: v.CreatedAt,
		})

	}

	// heldBookings := m.LoyaltyEarningRepository.ListHeldBookings(request.AgencyId, request.UserId)

	// for _, v := range heldBookings {

	// 	pointsActivity.HeldBookingActivityItems = append(pointsActivity.HeldBookingActivityItems, &loyalty.HeldBookingActivityItem{
	// 		BookingId: func() string {

	// 			if v.ObjectId > 0 {
	// 				return fmt.Sprintf("%d", v.ObjectId)
	// 			}

	// 			return "Bonus"
	// 		}(),

	// 		CustomerName: fmt.Sprintf("%s", v.CustomerName),

	// 		HotelName: func() string {

	// 			if v.ProductTypeId.Valid {

	// 				productTypeId := int(v.ProductTypeId.Int64)

	// 				if productTypeId == repository.ProductTypeIdTransfer {
	// 					return "Transfer"
	// 				}

	// 				if productTypeId == repository.ProductTypeIdAttraction {
	// 					return "Attraction"
	// 				}
	// 			}

	// 			return v.HotelName
	// 		}(),
	// 		HoldDate: func() string {

	// 			if v.HoldAt.Valid {
	// 				return utils.GetLocalProfileTime(request.AgencyId, v.HoldAt.Time).Format(utils.LayoutDDMMYYYY)
	// 			}

	// 			return "-"
	// 		}(),

	// 		CheckIn: func() string {

	// 			if v.CheckIn.Valid {

	// 				return v.CheckIn.Time.Format(utils.LayoutDDMMYYYY)
	// 			}

	// 			return "-"
	// 		}(),

	// 		CheckOut: func() string {

	// 			if v.CheckOut.Valid {

	// 				return v.CheckOut.Time.Format(utils.LayoutDDMMYYYY)
	// 			}

	// 			return "-"
	// 		}(),

	// 		Total: v.BookingTotal,

	// 		EarnedPointsAmount: v.Points,
	// 		Status: func() string {

	// 			if v.Status == repository.LoyaltyEarningStatusActive {

	// 				if tierLevel == nil || !v.HoldAt.Valid || !tierLevel.ExpirationDays.Valid {
	// 					return "No"
	// 				}

	// 				if v.HoldAt.Time.AddDate(0, 0, int(tierLevel.ExpirationDays.Int64)).Before(time.Now().UTC()) {
	// 					return "No"
	// 				}

	// 				return "Live"
	// 			}

	// 			return "No"
	// 		}(),

	// 		CreatedAt: v.CreatedAt,

	// 		UserSaleTierId: v.UserSaleTierId,
	// 	})

	// }

	userTransactions := m.UserTransactionRepository.ListBookingTransactions(request.AgencyId,
		request.UserId,
		[]repository.UserTransactionType{repository.UserTransactionTypeLoyaltyPayment})

	for _, v := range userTransactions {

		if v.Status != repository.UserTransactionStatusActive {
			continue
		}

		pointsActivity.Items = append(pointsActivity.Items, &loyalty.PointActivityItem{
			BookingId: func() string {

				if v.ObjectId > 0 {
					return fmt.Sprintf("%d", v.ObjectId)
				}

				return "-"
			}(),

			CustomerName: fmt.Sprintf("%s", v.CustomerName),

			HotelName: v.HotelName,
			BookingDate: func() string {

				if v.PaidAt.Valid {

					return utils.GetLocalProfileTime(request.AgencyId, v.PaidAt.Time).Format("02/01/2006 15:04:05")
				}

				return "-"
			}(),

			CheckIn: func() string {

				if v.CheckIn.Valid {

					return v.CheckIn.Time.Format(utils.LayoutDDMMYYYY)
				}

				return "-"
			}(),

			CheckOut: func() string {

				if v.CheckOut.Valid {

					return v.CheckOut.Time.Format(utils.LayoutDDMMYYYY)
				}

				return "-"
			}(),

			Total: v.BookingTotal,

			EarnedPointsAmount: -v.UserTransactionDetails.LoyaltyTransactionDetails.PointsUsed,
			Status: func() string {

				return "-"
			}(),

			CreatedAt: v.CreatedAt,

			BookingDetails: func() *loyalty.PointActivityItemBookingDetails {

				if v.RoomType != "" {

					return &loyalty.PointActivityItemBookingDetails{

						Hotel: &model.Hotel{
							Name:    v.HotelName,
							Address: fmt.Sprintf("%s, %s, %s", v.City, v.Address1, v.Address2),
						},

						Room: &model.Room{
							Name:              v.RoomType,
							IncludesBreakfast: v.BookingDetails.Breakfast,
						},

						NumOfRooms: len(v.BookingDetails.Rooms),

						NumOfGuests: func() int {

							numOfGuests := 0

							for _, room := range v.BookingDetails.Rooms {

								numOfGuests += len(room.Guests)
							}

							return numOfGuests
						}(),
					}
				}

				return nil
			}(),
		})
	}

	sort.Slice(pointsActivity.Items, func(i, j int) bool {
		return pointsActivity.Items[i].CreatedAt.After(pointsActivity.Items[j].CreatedAt)
	})

	balanceHistory = &loyalty.BalanceHistory{}

	items := []*loyalty.BalanceHistoryItemTransaction{}

	for _, v := range earnings {

		if v.Status != repository.LoyaltyEarningStatusActive {
			continue
		}

		items = append(items, &loyalty.BalanceHistoryItemTransaction{

			TransactionType: 1,
			Ref: func() string {

				if v.ObjectId > 0 {
					return fmt.Sprintf("%d", v.ObjectId)
				}

				return "-"
			}(),

			PointsAmount: v.Points * PointsToAmountRatio,
			CreatedAt:    v.CreatedAt,
		})
	}

	for _, v := range userTransactions {

		if v.Status != repository.UserTransactionStatusActive {
			continue
		}

		items = append(items, &loyalty.BalanceHistoryItemTransaction{

			TransactionType: 2,
			Ref: func() string {

				if v.ObjectId > 0 {
					return fmt.Sprintf("%d", v.ObjectId)
				}

				return "-"
			}(),
			PointsAmount: v.Amount,
			CreatedAt:    v.CreatedAt,
		})
	}

	From(items).GroupBy(func(i interface{}) interface{} {
		return i.(*loyalty.BalanceHistoryItemTransaction).CreatedAt.Format(utils.LayoutYYYYMMDD)
	}, func(i interface{}) interface{} {
		return i
	}).Select(func(i interface{}) interface{} {

		balanceDate := utils.AdjustYMD(i.(Group).Group[0].(*loyalty.BalanceHistoryItemTransaction).CreatedAt)

		balance := &loyalty.BalanceHistoryItem{

			BalanceDate: balanceDate.Format(utils.LayoutDD_Month_YYYY),
			CreatedAt:   balanceDate,
		}
		for _, v := range i.(Group).Group {

			balance.Items = append(balance.Items, v.(*loyalty.BalanceHistoryItemTransaction))
		}

		sort.Slice(balance.Items, func(i, j int) bool {
			return balance.Items[i].CreatedAt.Before(balance.Items[j].CreatedAt)
		})

		return balance
	}).ToSlice(&balanceHistory.Items)

	sort.Slice(balanceHistory.Items, func(i, j int) bool {
		return balanceHistory.Items[i].CreatedAt.Before(balanceHistory.Items[j].CreatedAt)
	})

	balanceValue := float32(0.0)

	for _, v := range balanceHistory.Items {

		for _, vi := range v.Items {

			if vi.TransactionType == 1 {
				balanceValue += vi.PointsAmount
			} else {
				balanceValue -= vi.PointsAmount
			}
		}

		v.PointsAmount = balanceValue
	}

	sort.Slice(balanceHistory.Items, func(i, j int) bool {
		return balanceHistory.Items[j].CreatedAt.Before(balanceHistory.Items[i].CreatedAt)
	})

	return
}
