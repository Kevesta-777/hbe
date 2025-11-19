package repository

import (
	"strings"
)

type Country struct {
	Code      string `gorm:"column:CountryCode"`
	Name      string `gorm:"column:CountryName"`
	SortIndex int    `gorm:"column:sort_index"`
}

func (m *Country) TableName() string {
	return "countrylist"
}

type ICountryRepository interface {
	GetByCode(code string) *Country
	List() []*Country
}

type CountryRepository struct {
	BaseRepository
}

func NewCountryRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CountryRepository {

	rep := &CountryRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CountryRepository) GetByCode(code string) *Country {

	ormDb := m.GetConnection()

	var country Country

	notFound := ormDb.Where(`"CountryCode" = ?`, strings.ToUpper(code)).First(&country).RecordNotFound()

	if notFound {
		return nil
	} else {
		return &country
	}
}

func (m *CountryRepository) List() []*Country {
	ormDb := m.GetConnection()

	var countries []*Country

	ormDb.Find(&countries)

	return countries
}
