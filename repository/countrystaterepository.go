package repository

type CountryState struct {
	Id          int    `gorm:"primary_key;column:id"`
	CountryCode string `gorm:"column:country_code"`
	StateCode   string `gorm:"column:state_code"`
	StateName   string `gorm:"column:state_name"`
}

func (m *CountryState) TableName() string {
	return "countrystate"
}

type ICountryStateRepository interface {
	ListStates() []*CountryState
	ListStatesByCountryCode(country_code string) []*CountryState
}

type CountryStateRepository struct {
	BaseRepository
}

func NewCountryStateRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CountryStateRepository {

	rep := &CountryStateRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CountryStateRepository) ListStates() []*CountryState {

	ormDb := m.GetConnection()

	var countryStates []*CountryState

	ormDb.Order("state_code").Find(&countryStates)

	return countryStates
}

func (m *CountryStateRepository) ListStatesByCountryCode(country_code string) []*CountryState {

	ormDb := m.GetConnection()

	var countryStates []*CountryState

	ormDb.Order("state_code").Where("country_code = ?", country_code).Find(&countryStates)

	return countryStates
}
