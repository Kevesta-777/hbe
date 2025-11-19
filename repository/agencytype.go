package repository

type AgencyType struct {
	Id         int    `gorm:"primary_key;column:agency_type_id"`
	AgencyType string `gorm:"column:agency_type"`
}

func (m *AgencyType) TableName() string {
	return "agency_type"
}

type IAgencyTypeRepository interface {
	GetList() []*AgencyType
}

type AgencyTypeRepository struct {
	BaseRepository
}

func NewAgencyTypeRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AgencyTypeRepository {

	rep := &AgencyTypeRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AgencyTypeRepository) GetList() []*AgencyType {

	ormDb := m.GetConnection()

	var agencyTypes []*AgencyType

	ormDb.Order("sort_order").Find(&agencyTypes)

	return agencyTypes
}
