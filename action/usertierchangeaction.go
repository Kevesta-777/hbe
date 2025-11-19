package action

import (
	"encoding/csv"
	"fmt"
	"os"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"
)

type UserTierChangeAction struct {
	Context                  *rrcontext.Context
	UserTierChangeRepository repository.IUserTierChangeRepository
	UserRepository           repository.IUserRepository
}

func NewUserTierChangeAction(context *rrcontext.Context) *UserTierChangeAction {

	return &UserTierChangeAction{
		Context:                  context,
		UserTierChangeRepository: context.RepositoryFactory.CreateUserTierChangeRepository(),
		UserRepository:           context.RepositoryFactory.CreateUserRepository(),
	}
}

func (m *UserTierChangeAction) UpgradeUserTiersFromFile(fileName string, months int) {

	// read file
	// go thru users
	// check current tier
	// no  - >
	//		create a tier change
	//		update user tier
	// yes - >
	//		print details , continue

	changeTime := utils.GetCurrentLocalCompanyTime()
	expiratonDate := changeTime.AddDate(0, months, 0)

	file, err := os.Open(fileName)

	if err != nil {
		fmt.Println("Failed to open file", fileName, err)
	}

	defer file.Close()

	reader := csv.NewReader(file)
	//reader.Comma = '\t'

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		var (
			agentId int
			err     error
		)

		agentId, err = strconv.Atoi(tableReader.GetValue("agent_id"))

		if err != nil {
			fmt.Println("Error reading agencyId >>", agentId, "<<")
			break
		}

		m.UpgradeUserTier(agentId, changeTime, expiratonDate)
	}

}

func (m *UserTierChangeAction) UpgradeUserTier(userId int, changeTime, expirationDate time.Time) {

	var currentTierChange = m.UserTierChangeRepository.Get(userId)

	if currentTierChange != nil {

		fmt.Println("User Id", userId, "has an active upgrade", currentTierChange)
		return
	}

	var user = m.UserRepository.Get(userId)

	if user == nil {
		fmt.Println("User", userId, "NOT FOUND")
		return
	}

	if user.LoyaltyTierLevelId == repository.LoyaltyTierLevelEnumPlatinum {
		fmt.Println("User", userId, "is Platinum. NOT UPGRADED")
		return
	}

	newLoyaltyTierId := user.LoyaltyTierLevelId + 1

	userTierChange := &repository.UserTierChange{
		UserId:                 user.Id,
		FromLoyaltyTierLevelId: user.LoyaltyTierLevelId,
		ToLoyaltyTierLevelId:   newLoyaltyTierId,
		ChangeDate:             changeTime,
		ExpirationDate:         expirationDate,
		CreatedAt:              changeTime,
	}

	m.UserTierChangeRepository.Save(userTierChange)

	err := m.UserRepository.UpdateLoyaltyTierField(user.Id, newLoyaltyTierId, changeTime)

	if err != nil {
		fmt.Println("User", userId, "failed to update from", user.LoyaltyTierLevelId, "to", newLoyaltyTierId)
		return
	}

	fmt.Println("User", userId, "UPGRADED from", user.LoyaltyTierLevelId, "to", newLoyaltyTierId)
}
