package repository

import (
	"database/sql"
	"time"
)

type DeferRule struct {
	Id          int           `gorm:"primary_key;column:id"`
	ProfileId   int           `gorm:"column:profile_id"`
	ProviderId  int           `gorm:"column:provider_id"`
	ProviderExt string        `gorm:"column:provider_ext"`
	AgencyId    int           `gorm:"column:agency_id"`
	DeferDays   sql.NullInt32 `gorm:"column:defer_days"`
	PayInDays   sql.NullInt32 `gorm:"column:payin_days"`
	CreatedAt   time.Time     `gorm:"column:created_at"`
	UpdatedAt   time.Time     `gorm:"column:updated_at"`
}

func (m *DeferRule) TableName() string {
	return "defer_rule"
}

type IDeferRuleRepository interface {
	ListByProfileIdProviderIdAgencyId(profileId, providerId int, providerExt string, agencyId int) []*DeferRule
	ListByProfileIdAgencyId(profileId, agencyId int) []*DeferRule
}

type DeferRuleRepository struct {
	BaseRepository
}

func NewDeferRuleRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DeferRuleRepository {

	rep := &DeferRuleRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DeferRuleRepository) ListByProfileIdProviderIdAgencyId(profileId, providerId int, providerExt string, agencyId int) []*DeferRule {

	ormDb := m.GetConnection()

	var deferRules []*DeferRule

	ormDb.Where("profile_id = ? and provider_id = ? and provider_ext = ? and agency_id = ?",
		profileId, providerId, providerExt, agencyId).Find(&deferRules)

	return deferRules
}

func (m *DeferRuleRepository) ListByProfileIdAgencyId(profileId, agencyId int) []*DeferRule {

	ormDb := m.GetConnection()

	var deferRules []*DeferRule

	ormDb.Where("profile_id = ? and (agency_id = ? or agency_id = 0)",
		profileId, agencyId).Find(&deferRules)

	return deferRules
}
