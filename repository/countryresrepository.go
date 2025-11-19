package repository

type CountryInt struct {
	Code     string `gorm:"column:countrycode"`
	Name     string `gorm:"column:countryname"`
	DotwCode int    `gorm:"column:dotw_code"`
}

func (m *CountryInt) TableName() string {
	return "country"
}

type ICountryIntRepository interface {
	GetByCodes(codes []string) []*CountryInt
}

type CountryIntRepository struct {
	BaseRepository
}

func NewCountryIntRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CountryIntRepository {

	rep := &CountryIntRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CountryIntRepository) GetByCodes(codes []string) []*CountryInt {

	ormDb := m.GetConnection()

	var countryInts []*CountryInt

	ormDb.Where(`countrycode in (?)`, codes).Find(&countryInts)

	return countryInts
}
