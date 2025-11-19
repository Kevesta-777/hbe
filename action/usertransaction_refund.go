package action

import (
	"roomres/action/loyalty"
	"roomres/model"
	"roomres/repository"
	"sort"
	"time"
)

func (m *UserTransactionAction) RefundBookingById(bookingId int) *model.UserTransactionRefundResponse {

	return m.RefundBooking(m.BookingRepository.Get(bookingId))
}

func (m *UserTransactionAction) RefundBooking(booking *repository.Booking) *model.UserTransactionRefundResponse {

	return m.Refund(&model.UserTransactionRefundRequest{
		AgencyId: booking.AgencyId,
		UserId:   booking.UserId,
		Amount:   booking.Total,

		ObjectType: repository.UserTransactionObjectTypeBooking,
		ObjectId:   booking.BookingId,
	})
}

func (m *UserTransactionAction) Refund(request *model.UserTransactionRefundRequest) *model.UserTransactionRefundResponse {

	response := &model.UserTransactionRefundResponse{Request: request, Success: true}

	if request.Amount == 0.0 {
		return response
	}

	objectTransactionStatus := m.GetObjectTransactionStatus(&model.UserTransactionObject{
		AgencyId:   request.AgencyId,
		ObjectType: request.ObjectType,
		ObjectId:   request.ObjectId})

	amountToRefund := request.Amount

	if objectTransactionStatus.PointAmountBalance > 0.0 {

		for earningId, balance := range objectTransactionStatus.EarningBalances {

			pointAmount := balance * loyalty.PointsToAmountRatio

			if pointAmount > amountToRefund {
				pointAmount = amountToRefund
			}

			userTransaction := &repository.UserTransaction{

				AgencyId: request.AgencyId,
				UserId:   request.UserId,

				ObjectType: int(request.ObjectType),
				ObjectId:   request.ObjectId,

				TransationType: repository.UserTransactionTypeLoyaltyPayment,
				Status:         repository.UserTransactionStatusInactive,

				Amount: -pointAmount,

				CreatedAt: time.Now().UTC(),

				UserTransactionDetails: &repository.UserTransactionDetails{
					LoyaltyTransactionDetails: &repository.LoyaltyTransactionDetails{
						PointsToAmountRatio: loyalty.PointsToAmountRatio,
						PointsUsed:          -pointAmount / loyalty.PointsToAmountRatio,
						LoyaltyPayments:     []*repository.LoyaltyPayment{{LoyaltyEarningId: earningId, Points: -pointAmount / loyalty.PointsToAmountRatio}},
					},
				},
			}

			m.UserTransactionRepository.Save(userTransaction)
			response.TransactionIds = append(response.TransactionIds, userTransaction.Id)

			// insert transaction
			amountToRefund -= pointAmount
		}

		response.RefundPointAmount = request.Amount - amountToRefund
	}

	if amountToRefund > 0.0 {

		// insert normal transaction
		userTransaction := &repository.UserTransaction{

			AgencyId: request.AgencyId,
			UserId:   request.UserId,

			ObjectType: int(request.ObjectType),
			ObjectId:   request.ObjectId,

			TransationType: repository.UserTransactionTypePayment,
			Status:         repository.UserTransactionStatusInactive,

			Amount: -amountToRefund,

			CreatedAt: time.Now().UTC(),

			UserTransactionDetails: &repository.UserTransactionDetails{},
		}

		m.UserTransactionRepository.Save(userTransaction)
		response.TransactionIds = append(response.TransactionIds, userTransaction.Id)

		response.RefundAmount = amountToRefund
	}

	m.UserTransactionRepository.UpdateTransactionStatus(request.AgencyId,
		request.UserId,
		response.TransactionIds,
		int(repository.UserTransactionStatusActive))

	return response
}

func (m *UserTransactionAction) GetObjectTransactionStatus(userObject *model.UserTransactionObject) *model.ObjectTransactionStatus {

	userTransactions := m.UserTransactionRepository.ListByObject(userObject.AgencyId,
		int(userObject.ObjectType),
		userObject.ObjectId,
		[]int{int(repository.UserTransactionStatusActive)})

	sort.Slice(userTransactions, func(i, j int) bool {

		return userTransactions[i].CreatedAt.Before(userTransactions[j].CreatedAt)
	})

	var (
		amountBalance      float32
		pointAmountBalance float32
	)

	earningBalances := map[int]float32{}

	for _, v := range userTransactions {

		if v.TransationType == repository.UserTransactionTypeLoyaltyPayment {
			pointAmountBalance += v.Amount

			for _, p := range v.UserTransactionDetails.LoyaltyTransactionDetails.LoyaltyPayments {

				if _, ok := earningBalances[p.LoyaltyEarningId]; !ok {
					earningBalances[p.LoyaltyEarningId] = 0.0
				}

				earningBalances[p.LoyaltyEarningId] += p.Points
			}

		} else if v.TransationType == repository.UserTransactionTypePayment {
			amountBalance += v.Amount
		}
	}

	return &model.ObjectTransactionStatus{
		UserObject: userObject,

		ObjectTransactions: userTransactions,

		EarningBalances: earningBalances,

		AmountBalance:      amountBalance,
		PointAmountBalance: pointAmountBalance,
	}
}
