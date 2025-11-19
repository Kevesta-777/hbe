package repository

import (
	"database/sql"
	"roomres/utils"
	"time"
)

type LoyaltyTierLevelEnum int

const (
	LoyaltyTierLevelEnumSilver   = 1
	LoyaltyTierLevelEnumGold     = 2
	LoyaltyTierLevelEnumPlatinum = 3
)

type LoyaltyTier struct {
	Id int `gorm:"primary_key;column:id"`

	ProfileId int `gorm:"column:profile_id"`

	AgencyId int `gorm:"column:agency_id"`

	TierLevel int `gorm:"column:tier_level"`

	EarningRate        float32 `gorm:"column:earning_rate"`
	TopHotelsMultipler float32 `gorm:"column:top_hotels_multiplier"`

	StartEarningDate time.Time `gorm:"column:start_earning_date"`
	EndEarningDate   time.Time `gorm:"column:end_earning_date"`

	ExpirationDate utils.NullTime `gorm:"column:expiration_date"`
	ExpirationDays sql.NullInt64  `gorm:"column:expiration_days"`

	CreatedAt time.Time `gorm:"column:created_at"`
}

func (m *LoyaltyTier) TableName() string {
	return "loyalty_tier"
}

type LoyaltyScope struct {
	EarningRate        float32 `json:"eR"`
	TopHotelsMultipler float32 `json:"tHM"`

	TopHotelIds []int `json:"tHI"`

	ExpirationType LoyaltyPromotionExpirationType `json:"eT"`
	ExpirationDate time.Time                      `json:"eD,omitempty"`
	ExpirationDays int                            `json:"eDs"`

	PromotionId int `json:"pI"`

	TierLevel int `json:"tL"`
}

type UserTierInfo struct {
	UserId                   int       `gorm:"column:id"`
	AgencyId                 int       `gorm:"column:agency_id"`
	ProfileId                int       `gorm:"column:profile_id"`
	LoyaltyTierLevelId       int       `gorm:"column:loyalty_tier_level_id"`
	BookingsToNextTier       int       `gorm:"column:bookings_to_next_tier"`
	PreviousPeriodBookings   int       `gorm:"column:previous_period_bookings"`
	CurrentPeriodBookings    int       `gorm:"column:current_period_bookings"`
	UserLoyaltyAnniversaryAt time.Time `gorm:"column:user_loyalty_anniversary_at"`
}

type ILoyaltyTierRepository interface {
	ListByProfileAndAgency(profileId, agencyId, providerId int) []*LoyaltyTier
	ListByProfileAndAgencyAndTierLevel(profileId, agencyId, tierLevel, providerId int) *LoyaltyTier
	ListByProfile(profileId int) []*LoyaltyTier

	ListUserTierInfo() []*UserTierInfo

	GetNumberOfBookingsForLastAnniversary(
		userId int,
		profileId int,
		lastAnniversaryDate *time.Time) (prevInfo *UserLoyaltyLastAnniversaryInfo, nextInfo *UserLoyaltyLastAnniversaryInfo)
	GetLoyaltyJoiningDate(userId int64) *UserLoyaltyJoiningDateInfo
	ListTierReportUpdates() []*LoyaltyTierReport
	ListTierReportByUserId(userId int) []*LoyaltyTierReport
	ListTierReportByDefault() []*LoyaltyTierReport
	ListBehaviouralTierReportUpdates() []*LoyaltyTierReport
	ListBookingsToNextTierReportUpdates() []*LoyaltyTierReport
	ListUserLoyaltyActivation(userId int) []*UserLoyaltyActivation
}

type LoyaltyTierRepository struct {
	BaseRepository
}

func NewLoyaltyTierRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltyTierRepository {

	rep := &LoyaltyTierRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *LoyaltyTierRepository) ListByProfileAndAgency(profileId, agencyId, providerId int) []*LoyaltyTier {

	ormDb := m.GetConnection()

	var loyaltyTiers []*LoyaltyTier

	ormDb.Where(`profile_id = ? and agency_id = ? and provider_id = ?`, profileId, agencyId, providerId).Find(&loyaltyTiers)

	return loyaltyTiers
}

func (m *LoyaltyTierRepository) ListByProfileAndAgencyAndTierLevel(profileId, agencyId, tierLevel, providerId int) *LoyaltyTier {

	ormDb := m.GetConnection()

	var loyaltyTiers []*LoyaltyTier

	ormDb.Where(`profile_id = ? and agency_id = ? and tier_level = ? and provider_id = ?`, profileId, agencyId, tierLevel, providerId).Find(&loyaltyTiers)

	if len(loyaltyTiers) > 0 {
		return loyaltyTiers[0]
	}

	return nil
}

func (m *LoyaltyTierRepository) ListByProfile(profileId int) []*LoyaltyTier {

	ormDb := m.GetConnection()

	var loyaltyTiers []*LoyaltyTier

	ormDb.Where(`profile_id = ?`, profileId).Find(&loyaltyTiers)

	return loyaltyTiers
}
