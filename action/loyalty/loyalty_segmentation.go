package loyalty

import (
	"fmt"
	"roomres/model"
)

func (m *LoyaltyAction) RefreshSegmentHistoryAction() {
	fmt.Println("Starting loyalty Segmentation Agents")
	userMap := make(map[int]*model.SegmentationHistoryItem)
	users := m.LoyaltySegmentRepository.UserSegmentationList()
	for _, user := range users {
		userMap[user.UserID] = (*model.SegmentationHistoryItem)(user)
	}
	agentStatusList := [5]int{0, 1, 2, 5, 10}
	for profileId := 1; profileId <= 4; profileId++ {
		fmt.Println("RefreshSegmentHistoryAction profile", profileId)
		for agentStatus := 0; agentStatus < 5; agentStatus++ {
			fmt.Println("RefreshSegmentHistoryAction agentStatus", agentStatus)
			for col := 1; col <= 4; col++ {
				for row := 1; row <= 3; row++ {
					segmentUserList := m.LoyaltySegmentRepository.GetSegmentAgentsList(profileId, agentStatusList[agentStatus], row, col)
					for _, su := range segmentUserList {
						if userMap[su.UserID] != nil {
							if row != userMap[su.UserID].RowNum || col != userMap[su.UserID].ColNum {
								m.LoyaltySegmentRepository.Create(su.UserID, row, col)
							}
						} else {
							m.LoyaltySegmentRepository.Create(su.UserID, row, col)
						}

						userSegmentationItems := m.LoyaltySegmentRepository.GetSegmentFromUser(su.UserID)

						if len(userSegmentationItems) > 0 {

							if userSegmentationItems[0].RowNum != row || userSegmentationItems[0].ColNum != col {

								err := m.UserRepository.UpdateLoyaltySegmentationRowCol(su.UserID, row, col)

								if err != nil {
									fmt.Println("users segment update error ", su.UserID, err)
								}

								fmt.Println("users segment update ",
									su.UserID, "(", userSegmentationItems[0].RowNum, userSegmentationItems[0].ColNum, ") -> ",
									"(", row, col, ")")
							}
						}
					}
				}
			}
		}
	}
	fmt.Println("Finished loyalty Segmentation Agents")
}
