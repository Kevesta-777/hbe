package repository

type AgencyBuyingGroup struct {
	Id              int    `gorm:"primary_key;column:id"`
	BuyingGroupName string `gorm:"column:buying_group_name"`
	SortOrder       int    `gorm:"column:sort_order"`
}

func (m *AgencyBuyingGroup) TableName() string {
	return "agency_buying_group"
}

type IAgencyBuyingGroupRepository interface {
	GetList() []*AgencyBuyingGroup
}

type AgencyBuyingGroupRepository struct {
	BaseRepository
}

func NewAgencyBuyingGroupRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AgencyBuyingGroupRepository {

	rep := &AgencyBuyingGroupRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AgencyBuyingGroupRepository) GetList() []*AgencyBuyingGroup {

	ormDb := m.GetConnection()

	var agencyBuyingGroups []*AgencyBuyingGroup

	ormDb.Order("sort_order").Find(&agencyBuyingGroups)

	return agencyBuyingGroups
}
