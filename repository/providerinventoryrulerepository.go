package repository

type ProviderInventoryRule struct {

	ProviderId int `gorm:"column:provider_id"`
	SupportingProviderId int `gorm:"column:supporting_provider_id"`
	SortOrder int `gorm:"column:sort"`
	ProfileId int `gorm:"column:profile_id"`
}

func (m *ProviderInventoryRule) TableName() string {
	return "provider_inventory_rules"
}

type IProviderInventoryRuleRepository interface {
	List() []*ProviderInventoryRule
}

type ProviderInventoryRuleRepository struct {
	BaseRepository
}

func NewProviderInventoryRuleRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProviderInventoryRuleRepository {

	rep := &ProviderInventoryRuleRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProviderInventoryRuleRepository) List() []*ProviderInventoryRule {

	ormDb := m.GetConnection()

	var rules []*ProviderInventoryRule

	ormDb.Find(&rules)

	return rules
}