package action

import (
	"fmt"
	"roomres/action/loyalty"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *UserTransactionAction) Charge(request *model.UserTransactionRequest) *model.UserTransactionResponse {

	agency := m.Context.Agency

	if agency == nil || agency.Id != request.AgencyId {

		agency = m.AgencyRepository.Get(request.AgencyId)
	}

	return m.ChargeByAgency(agency, request)
}

func (m *UserTransactionAction) ChargeByAgency(agency *repository.Agency, request *model.UserTransactionRequest) *model.UserTransactionResponse {

	transactionResponse := &model.UserTransactionResponse{

		AgencyId: request.AgencyId,
		UserId:   request.UserId,

		TotalAmount:  request.TotalAmount,
		PointsAmount: request.PointsToUse,

		ChargeAmount: 0.0,

		Success: false,
	}

	if !agency.IsLoyaltyActive() /*!m.Context.Agency.IsLoyaltyActive()*/ {

		transactionResponse.PointsAmount = 0.0
		transactionResponse.ChargeAmount = transactionResponse.TotalAmount
		transactionResponse.Success = true
		transactionResponse.TransactionIds = []int{0} // dummy transaction to activate

		return transactionResponse
	}

	totalPointsToUseAmount := request.PointsToUse * loyalty.PointsToAmountRatio

	transactionResponse.PointsAmount = totalPointsToUseAmount

	if transactionResponse.PointsAmount < transactionResponse.TotalAmount {
		transactionResponse.ChargeAmount = transactionResponse.TotalAmount - transactionResponse.PointsAmount
	}

	var availableEarnings *model.AvailableEarnings

	if totalPointsToUseAmount > 0.0 {
		availableEarnings = m.LoyaltyAction.GenerateAvailableEarnings(request.AgencyId, request.UserId)
	}

	for _, item := range request.Items {

		userTransactionResponseItem := &model.UserTransactionResponseItem{BookingId: item.ObjectId}

		pointsToUseAmount := totalPointsToUseAmount

		if totalPointsToUseAmount >= item.Amount {
			pointsToUseAmount = item.Amount
		}

		pointsToUseAmount = float32(utils.RoundOn(float64(pointsToUseAmount), 0.5, 2))

		amount := item.Amount - pointsToUseAmount

		amount = float32(utils.RoundOn(float64(amount), 0.5, 2))

		var userTransactionAmount *repository.UserTransaction

		if amount > 0.05 {

			userTransactionAmount = &repository.UserTransaction{

				AgencyId: request.AgencyId,
				UserId:   request.UserId,

				ObjectType: int(item.ObjectType),
				ObjectId:   item.ObjectId,

				TransationType: repository.UserTransactionTypePayment,
				Status:         repository.UserTransactionStatusInactive,

				Amount: amount,

				CreatedAt: time.Now().UTC(),

				UserTransactionDetails: &repository.UserTransactionDetails{},
			}
		}

		var userTransactionPoints *repository.UserTransaction

		if pointsToUseAmount > 0.0 {

			pointsToAllocate := pointsToUseAmount / loyalty.PointsToAmountRatio

			userTransactionPoints = &repository.UserTransaction{

				AgencyId: request.AgencyId,
				UserId:   request.UserId,

				ObjectType: int(item.ObjectType),
				ObjectId:   item.ObjectId,

				TransationType: repository.UserTransactionTypeLoyaltyPayment,
				Status:         repository.UserTransactionStatusInactive,

				Amount: pointsToUseAmount,

				CreatedAt: time.Now().UTC(),

				UserTransactionDetails: &repository.UserTransactionDetails{
					LoyaltyTransactionDetails: &repository.LoyaltyTransactionDetails{
						PointsToAmountRatio: loyalty.PointsToAmountRatio,
						PointsUsed:          pointsToAllocate,
					},
				},
			}

			for _, v := range availableEarnings.Items {

				fmt.Printf("EARNINGS TO USE:  %v \n", *v.Earning)

				if v.Earning.Status != repository.LoyaltyEarningStatusActive {
					continue
				}

				fmt.Printf("EARNINGS USED:  %v \n", *v.Earning)

				loyaltyPayment := &repository.LoyaltyPayment{LoyaltyEarningId: v.Earning.Id}

				if pointsToAllocate > v.AvailablePoints {

					loyaltyPayment.Points = v.AvailablePoints
				} else {

					loyaltyPayment.Points = pointsToAllocate
				}

				userTransactionPoints.UserTransactionDetails.LoyaltyTransactionDetails.LoyaltyPayments =
					append(
						userTransactionPoints.UserTransactionDetails.LoyaltyTransactionDetails.LoyaltyPayments,
						loyaltyPayment,
					)

				pointsToAllocate -= loyaltyPayment.Points

				if pointsToAllocate <= 0.0 {
					break
				}

			}
		}

		userTransactionResponseItem.TotalAmount = item.Amount

		if userTransactionAmount != nil && userTransactionAmount.Amount > 0.0 {

			m.UserTransactionRepository.Save(userTransactionAmount)

			transactionResponse.TransactionIds = append(transactionResponse.TransactionIds, userTransactionAmount.Id)

			userTransactionResponseItem.ChargeAmount = userTransactionAmount.Amount
		}

		if userTransactionPoints != nil && userTransactionPoints.Amount > 0.0 {

			m.UserTransactionRepository.Save(userTransactionPoints)
			transactionResponse.TransactionIds = append(transactionResponse.TransactionIds, userTransactionPoints.Id)

			userTransactionResponseItem.PointsAmount = userTransactionPoints.Amount
		}

		totalPointsToUseAmount -= pointsToUseAmount

		transactionResponse.Items = append(transactionResponse.Items, userTransactionResponseItem)
	}

	transactionResponse.FullAmountPaidByPoints = utils.RoundOn(float64(transactionResponse.PointsAmount), 0.5, 2) ==
		utils.RoundOn(float64(transactionResponse.TotalAmount), 0.5, 2)
	transactionResponse.Success = true

	return transactionResponse
}
