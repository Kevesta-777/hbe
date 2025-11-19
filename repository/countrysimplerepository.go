package repository

type CountrySimple struct {
	Id   int    `gorm:"column:countryid"`
	Name string `gorm:"column:countryname"`
	Code string `gorm:"column:countrycode"`
}

func (m *CountrySimple) TableName() string {
	return "country"
}

type ICountrySimpleRepository interface {
	List() []*CountrySimple
}

type CountrySimpleRepository struct {
	BaseRepository
}

func NewCountrySimpleRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CountrySimpleRepository {

	rep := &CountrySimpleRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CountrySimpleRepository) List() []*CountrySimple {
	ormDb := m.GetConnection()

	var countries []*CountrySimple

	ormDb.Find(&countries)

	return countries
}
