package utils

import "time"

type LoyaltyExpirationManager struct {
	CurrentDate         time.Time
	CurrentDateAdjusted time.Time

	ThisMondayDate    time.Time
	ThisMondayEndDate time.Time

	NextMondayDate    time.Time
	NextMondayEndDate time.Time

	ThisMonthDate    time.Time
	ThisMonthEndDate time.Time

	NextMonthDate    time.Time
	NextMonthEndDate time.Time

	Next30DaysDate    time.Time
	Next30DaysEndDate time.Time
}

func NewLoyaltyExpirationManager(currentDate time.Time) *LoyaltyExpirationManager {

	loyaltyExpirationManager := &LoyaltyExpirationManager{CurrentDate: currentDate}

	loyaltyExpirationManager.CurrentDateAdjusted = AdjustYMD(currentDate)

	loyaltyExpirationManager.ThisMondayDate = GetFirstWeekdayBefore(loyaltyExpirationManager.CurrentDateAdjusted, time.Monday)
	loyaltyExpirationManager.NextMondayDate = loyaltyExpirationManager.ThisMondayDate.AddDate(0, 0, 7)

	loyaltyExpirationManager.ThisMondayEndDate = loyaltyExpirationManager.NextMondayDate.Add(-time.Nanosecond)
	loyaltyExpirationManager.NextMondayEndDate = loyaltyExpirationManager.NextMondayDate.
		AddDate(0, 0, 7).Add(-time.Nanosecond)

	loyaltyExpirationManager.ThisMonthDate = time.Date(
		loyaltyExpirationManager.CurrentDateAdjusted.Year(),
		loyaltyExpirationManager.CurrentDateAdjusted.Month(),
		1, 0, 0, 0, 0, loyaltyExpirationManager.CurrentDateAdjusted.Location())

	loyaltyExpirationManager.NextMonthDate = loyaltyExpirationManager.ThisMonthDate.AddDate(0, 1, 0)

	loyaltyExpirationManager.ThisMonthEndDate = loyaltyExpirationManager.ThisMonthDate.AddDate(0, 1, 0).Add(-time.Nanosecond)
	loyaltyExpirationManager.NextMonthEndDate = loyaltyExpirationManager.NextMonthDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	loyaltyExpirationManager.Next30DaysDate = loyaltyExpirationManager.CurrentDateAdjusted
	loyaltyExpirationManager.Next30DaysEndDate = loyaltyExpirationManager.Next30DaysDate.AddDate(0, 0, 30).Add(-time.Nanosecond)

	return loyaltyExpirationManager
}

func (m *LoyaltyExpirationManager) CalculateExpiringPoints(expirationDate time.Time, points float32) (
	expiringThisWeek float32, expiringNextWeek float32, expiringThisMonth float32, expiringNextMonth float32, expiringNext30Days float32,
) {

	if TimeBetween(expirationDate, m.ThisMondayDate, m.ThisMondayEndDate) {
		expiringThisWeek = points
	}

	if TimeBetween(expirationDate, m.NextMondayDate, m.NextMondayEndDate) {
		expiringNextWeek = points
	}

	if TimeBetween(expirationDate, m.ThisMonthDate, m.ThisMonthEndDate) {
		expiringThisMonth = points
	}

	if TimeBetween(expirationDate, m.NextMonthDate, m.NextMonthEndDate) {
		expiringNextMonth = points
	}

	if TimeBetween(expirationDate, m.Next30DaysDate, m.Next30DaysEndDate) {
		expiringNext30Days = points
	}

	return
}
