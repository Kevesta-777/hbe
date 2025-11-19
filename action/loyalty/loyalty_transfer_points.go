package loyalty

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *LoyaltyAction) TransferPointsAgentRelocationById(userId, agencyIdFrom int) *model.LoyaltyInfoResponse {

	user := m.UserRepository.Get(userId)

	return m.TransferPointsAgentRelocation(user, agencyIdFrom)
}

func (m *LoyaltyAction) TransferPointsAgentRelocation(user *repository.User, agencyIdFrom int) *model.LoyaltyInfoResponse {

	userFrom := m.UserRepository.Get(user.Id)
	userFrom.AgencyId = agencyIdFrom

	oldBalance := m.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{AgencyId: userFrom.AgencyId, UserId: userFrom.Id})

	fmt.Printf("oldBalance %v \n", &oldBalance)

	m.TransferPoints(userFrom, user, oldBalance.LoyaltyPoints, oldBalance.LatestExpirationDate)

	newBalance := m.GetUserLoyaltyInfo(&model.LoyaltyInfoRequest{AgencyId: user.AgencyId, UserId: user.Id})

	return newBalance
}

func (m *LoyaltyAction) TransferPoints(userFrom, userTo *repository.User, points float32, expirationDate time.Time) {

	if points == 0.0 {
		return
	}

	// deduct points from the source account
	m.DepositPoints(userFrom.AgencyId, userFrom.Id, -points, expirationDate)

	// add points from the destination account
	m.DepositPoints(userTo.AgencyId, userTo.Id, points, expirationDate)
}

func (m *LoyaltyAction) DepositPoints(agencyId, userId int, points float32, expirationDate time.Time) *repository.LoyaltyEarning {

	loyaltyEarning := &repository.LoyaltyEarning{}

	loyaltyEarning.AgencyId = agencyId
	loyaltyEarning.UserId = userId

	loyaltyEarning.ObjectType = repository.LoyaltyEarningObjectTypeRelocation
	loyaltyEarning.ObjectId = 0

	loyaltyEarning.CreatedAt = time.Now()
	loyaltyEarning.ExpireAt = expirationDate

	loyaltyEarning.SectionType = 1
	loyaltyEarning.Status = 1

	loyaltyEarning.Points = points

	loyaltyEarning = m.LoyaltyEarningRepository.Save(loyaltyEarning)

	return loyaltyEarning
}
