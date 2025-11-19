package repository

import "strings"

type Airport struct {
	Id          int64   `gorm:"primary_key;column:AirportID"`
	AirportCode string  `gorm:"column:AirportCode"`
	AirportName string  `gorm:"column:AirportName"`
	Lat         float32 `gorm:"column:Latitude"`
	Lon         float32 `gorm:"column:Longitude"`
	SortIndex   int     `gorm:"column:sort_index"`
	CountryCode string  `gorm:"column:CountryCode"`
}

func (m *Airport) TableName() string {
	return "airportcoordinateslist"
}

func (m *Airport) RetreiveAirportName() string {

	name := ""

	a := strings.Index(m.AirportName, "(")
	b := strings.LastIndex(m.AirportName, ")")

	if a > -1 && b > -1 {

		substr := m.AirportName[a+1 : b]
		c := strings.Index(substr, "-")

		if c > -1 {
			name = substr[c+1:]
		}
	}

	return name
}

type IAirportRepository interface {
	ListAll() []*Airport
	ListByCountry(countryCode string) []*Airport
	Get(airportCode string) *Airport
}

type AirportRepository struct {
	BaseRepository
}

func NewAirportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AirportRepository {

	rep := &AirportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AirportRepository) ListAll() []*Airport {

	ormDb := m.GetConnection()

	var airports []*Airport

	ormDb.Find(&airports)

	return airports
}

func (m *AirportRepository) ListByCountry(countryCode string) []*Airport {

	ormDb := m.GetConnection()

	var airports []*Airport

	ormDb.Where(`"CountryCode"=?`, countryCode).Find(&airports)

	return airports
}

func (m *AirportRepository) Get(airportCode string) *Airport {

	ormDb := m.GetConnection()

	var airport *Airport = &Airport{}

	ormDb.Where(`"AirportCode"=?`, airportCode).First(&airport)

	return airport
}
