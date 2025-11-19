package bd

import (
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *BdAction) UpdateUserStats(currentDate time.Time) {

	logItemsChannel := make(chan *repository.PriceLog, 1)
	stopChannel := make(chan bool)

	go func() {
		m.PriceLogRepository.ListShortCreatedAtFrom(logItemsChannel, stopChannel, currentDate.AddDate(0, 0, -90))
	}()

	userStatsMap := map[int]*repository.UserStats{}

	exitFor := false
	for !exitFor {
		select {
		case nextRecord := <-logItemsChannel:
			{

				if nextRecord.RequestTypeId != model.PricelogPayloadTypeId_SearchRaw {
					break
				}

				//fmt.Printf("%v \n", *nextRecord)

				if _, ok := userStatsMap[nextRecord.UserId]; !ok {
					userStatsMap[nextRecord.UserId] = &repository.UserStats{
						UserId:              nextRecord.UserId,
						Last7daysSearches:   0,
						Last21daysSearches:  0,
						Last90daysSearches:  0,
						Last30daysSearches:  0,
						DaysSinceLastSearch: 0,
						LastSearchAt:        utils.NullTime{},
					}
				}

				userStats := userStatsMap[nextRecord.UserId]

				if currentDate.Sub(nextRecord.RequestedAt).Hours() < 90*24.0 {
					userStats.Last90daysSearches++
				}

				if currentDate.Sub(nextRecord.RequestedAt).Hours() < 30*24.0 {
					userStats.Last30daysSearches++
				}

				if currentDate.Sub(nextRecord.RequestedAt).Hours() < 21*24.0 {
					userStats.Last21daysSearches++
				}

				if currentDate.Sub(nextRecord.RequestedAt).Hours() < 7*24.0 {
					userStats.Last7daysSearches++
				}

				if !userStats.LastSearchAt.Valid || userStats.LastSearchAt.Time.Before(nextRecord.RequestedAt) {
					userStats.LastSearchAt.Valid = true
					userStats.LastSearchAt.Time = nextRecord.RequestedAt
				}
			}
		case <-stopChannel:
			{
				exitFor = true
			}
		}
	}

	updatedAt := time.Now().UTC()

	for _, stats := range userStatsMap {

		var oldUserStats = m.UserStatsRepository.Get(stats.UserId)

		//fmt.Printf("%v \n", oldUserStats)

		stats.UpdatedAt = updatedAt

		if oldUserStats == nil {

			m.UserStatsRepository.Create(stats)
		} else {

			//fmt.Printf(" --- %v \n", stats)

			oldUserStats.Last7daysSearches = stats.Last7daysSearches
			oldUserStats.Last21daysSearches = stats.Last21daysSearches
			oldUserStats.Last30daysSearches = stats.Last30daysSearches
			oldUserStats.Last90daysSearches = stats.Last90daysSearches
			oldUserStats.LastSearchAt = stats.LastSearchAt
			oldUserStats.UpdatedAt = stats.UpdatedAt
			oldUserStats.DaysSinceLastSearch = stats.DaysSinceLastSearch

			m.UserStatsRepository.Update(oldUserStats)
		}
	}

	m.UserStatsRepository.ResetSearches(updatedAt.Add(-time.Hour))
}

func (m *BdAction) UpdateUserStatsBookings(currentDate time.Time) {

	m.UserStatsRepository.UpdateBookings(currentDate)
	m.UserStatsRepository.ResetBookings(currentDate)
	m.UserStatsRepository.ResetQuotes(currentDate)
}
