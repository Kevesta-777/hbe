package bd

import (
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *BdAction) GetDuration(periodTypeId int) time.Duration {

	if periodTypeId == repository.PeriodTypeIdHour {
		return time.Hour
	}

	if periodTypeId == repository.PeriodTypeIdDay {
		return time.Hour * 24
	}

	if periodTypeId == repository.PeriodTypeIdWeek {
		return time.Hour * 24 * 7
	}

	return 0
}

func (m *BdAction) GetQuarter(date time.Time) int {

	return int(date.Month())/4 + 1
}

func (m *BdAction) CreateDates(periodTypeId int, year int) {

	periodDuration := m.GetDuration(periodTypeId)

	if periodDuration == 0 {
		return
	}

	bdDates := m.GenerateYearlyDates(periodTypeId, periodDuration, year)

	for _, date := range bdDates {

		m.BdDateRepository.Create(date)
	}
}

func (m *BdAction) GenerateYearlyDates(periodTypeId int, periodDuration time.Duration, year int) []*repository.BdDate {

	bdDates := []*repository.BdDate{}

	currentDate := time.Now().UTC()

	fromDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	dateValue := fromDate
	toDate := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)

	for dateValue.Before(toDate) {

		sydDate := utils.GetLocalCompanyTime(dateValue)

		bdDate := &repository.BdDate{
			PeriodTypeId: periodTypeId,
			Year:         sydDate.Year(),
			Quarter:      m.GetQuarter(sydDate),
			Month:        int(sydDate.Month()),
			Day:          sydDate.Day(),
			ValueUtc:     dateValue,
			CreatedAt:    currentDate,
		}

		bdDates = append(bdDates, bdDate)

		dateValue = dateValue.Add(periodDuration)
	}

	return bdDates
}
