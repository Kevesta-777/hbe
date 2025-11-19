package loyalty

import (
	"roomres/model/loyalty"
	"roomres/repository"
	"time"
)

func (m *LoyaltyAction) ImportEarning(earningImport *loyalty.EarningImport) *repository.LoyaltyEarning {

	loyaltyEarning := &repository.LoyaltyEarning{}

	user := m.UserRepository.Get(earningImport.AgentId)
	agency:= m.AgencyRepository.Get(user.AgencyId)


	loyaltyEarning.AgencyId = agency.Id
	loyaltyEarning.UserId = user.Id

	loyaltyEarning.ObjectType = 1
	loyaltyEarning.ObjectId = 0

	loyaltyEarning.CreatedAt = time.Now()
	loyaltyEarning.ExpireAt = earningImport.ExpireAt

	loyaltyEarning.SectionType = 1
	loyaltyEarning.Status = 1

	loyaltyEarning.Points = earningImport.Points


	loyaltyEarning = m.LoyaltyEarningRepository.Save(loyaltyEarning)

	return loyaltyEarning
}
