package repository

import (
	"database/sql"
	"time"
)

type LoyaltyTierReport struct {
	ProfileId                           int          `gorm:"column:profile_id"`
	AgentId                             int          `gorm:"column:agent_id"`
	AgentEmail                          string       `gorm:"column:agent_email"`
	AgencyId                            int          `gorm:"column:agency_id"`
	PreviousMembershipYearBookings      int          `gorm:"column:previous_membership_year_bookings"`
	CurrentMembershipYearBookings       int          `gorm:"column:current_membership_year_bookings"`
	PromotionStatus                     int          `gorm:"column:promotion_status"`
	PromotionToDate                     sql.NullTime `gorm:"column:promotion_to_date"`
	ActualStatus                        int          `gorm:"column:actual_status"`
	BehaviourStatus                     int          `gorm:"column:behavioural_status"`
	PrevYearBehaviourStatus             int          `gorm:"column:prev_year_behavioural_status"`
	CurrentYearBehaviourStatus          int          `gorm:"column:current_year_behavioural_status"`
	CurrentLiveStatus                   int          `gorm:"column:current_live_status"`
	UserLoyaltyActivationAt             time.Time    `gorm:"column:user_loyalty_activation_at"`
	UserLoyaltyActivationCurrentYearAt  time.Time    `gorm:"column:user_loyalty_activation_at_current"`
	UserLoyaltyActivationNextYearAt     time.Time    `gorm:"column:user_loyalty_activation_at_next"`
	UserLoyaltyActivationPreviousYearAt time.Time    `gorm:"column:user_loyalty_activation_at_prev"`
	BookingsToNextTier                  int          `gorm:"column:bookings_to_next_tier"`
	BookingsToKeepCurrentTier           int          `gorm:"column:bookings_to_keep_current_tier"`
	BookingsToNextTierDeadlineFrom      time.Time    `gorm:"column:bookings_to_next_tier_deadline_from"`
	BookingsToNextTierDeadlineTo        time.Time    `gorm:"column:bookings_to_next_tier_deadline_to"`
	CurrentBehaviourStatus              int          `gorm:"column:current_behavioural_status"`
	CurrentBookingsToNextTier           int          `gorm:"column:current_bookings_to_next_tier"`
}

type UserLoyaltyActivation struct {
	UserId                     int       `gorm:"column:id"`
	LoyaltyActivationAt        time.Time `gorm:"column:user_loyalty_activation_at"`
	LoyaltyActivationAtCurrent time.Time `gorm:"column:user_loyalty_activation_at_current"`
	LoyaltyActivationAtPrev    time.Time `gorm:"column:user_loyalty_activation_at_prev"`
}

func (m *LoyaltyTierRepository) ListUserLoyaltyActivation(userId int) []*UserLoyaltyActivation {

	ormDb := m.GetConnection()

	var userLoyaltyActivationItems []*UserLoyaltyActivation

	ormDb.Raw(Loyalty6NumbersReportSQLActivation_Full_SingleAgent, userId).Find(&userLoyaltyActivationItems)

	return userLoyaltyActivationItems

}

func (m *LoyaltyTierRepository) ListTierReportUpdates() []*LoyaltyTierReport {

	ormDb := m.GetConnection()

	var loyaltyTierReportItems []*LoyaltyTierReport

	ormDb.Raw(Loyalty6NumbersReportSQLBase_Diff).Find(&loyaltyTierReportItems)

	return loyaltyTierReportItems

}

func (m *LoyaltyTierRepository) ListBehaviouralTierReportUpdates() []*LoyaltyTierReport {

	ormDb := m.GetConnection()

	var loyaltyTierReportItems []*LoyaltyTierReport

	ormDb.Raw(Loyalty6NumbersReportSQLBase_BehaviouralDiff).Find(&loyaltyTierReportItems)

	return loyaltyTierReportItems

}

func (m *LoyaltyTierRepository) ListBookingsToNextTierReportUpdates() []*LoyaltyTierReport {

	ormDb := m.GetConnection()

	var loyaltyTierReportItems []*LoyaltyTierReport

	ormDb.Raw(Loyalty6NumbersReportSQLBase_BookingsToNextTierDiff).Find(&loyaltyTierReportItems)

	return loyaltyTierReportItems

}

func (m *LoyaltyTierRepository) ListTierReportByUserId(userId int) []*LoyaltyTierReport {

	ormDb := m.GetConnection()

	var loyaltyTierReportItems []*LoyaltyTierReport

	ormDb.Raw(Loyalty6NumbersReportSQLBase_SingleUser, userId, userId).Find(&loyaltyTierReportItems)

	return loyaltyTierReportItems
}

func (m *LoyaltyTierRepository) ListTierReportByDefault() []*LoyaltyTierReport {

	ormDb := m.GetConnection()

	var loyaltyTierReportItems []*LoyaltyTierReport

	ormDb.Raw(Loyalty6NumbersReportSQLBase_AllUsers).Find(&loyaltyTierReportItems)

	return loyaltyTierReportItems
}
