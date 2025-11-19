package repository

import (
	"log"
	//"github.com/jinzhu/gorm"
)

type CarRentalLocation struct {
	Id           int     `gorm:"primary_key;column:id"`
	CountryId    int     `gorm:"column:country_id"`
	CountryCode  string  `gorm:"column:country_code"`
	CountryName  string  `gorm:"column:country_name"`
	LocationType string  `gorm:"column:location_type"`
	CityId       int     `gorm:"column:city_id"`
	AirportId    int     `gorm:"column:airport_id"`
	LocationName string  `gorm:"column:location_name"`
	Latitude     float64 `gorm:"column:latitude"`
	Longitude    float64 `gorm:"column:longitude"`
	StateCode    string  `gorm:"column:state_code"`
	Iata         string  `gorm:"column:iata"`
}

func (m *CarRentalLocation) TableName() string {
	return "carnect_location"
}

type ICarRentalLocationRepository interface {
	Get(id int) *CarRentalLocation
	Save(carrentalLocation *CarRentalLocation)
	Search(query string) []*CarRentalLocation
}

type CarRentalLocationRepository struct {
	BaseRepository
}

func NewCarRentalLocationRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CarRentalLocationRepository {

	rep := &CarRentalLocationRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CarRentalLocationRepository) Search(query string) []*CarRentalLocation {

	ormDb := m.GetConnection()

	var destinations []*CarRentalLocation

	ormDb.Raw(`select a.id, a.country_id, a.country_code, a.country_name, a.location_type, a.city_id, a.airport_id, a.location_name, a.iata, a.latitude, a.longitude, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
				FROM 
					to_tsquery(
						'english', 
						regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
					) AS q, 
					carnect_location a
				WHERE search_tsv @@ q
				order by rank desc limit 10`,
		query).Find(&destinations)

	return destinations
}

func (m *CarRentalLocationRepository) Get(id int) *CarRentalLocation {

	ormDb := m.GetConnection()

	var carrentalLocation *CarRentalLocation = &CarRentalLocation{}

	notFound := ormDb.Where("Id=?", id).First(carrentalLocation).RecordNotFound()

	//defer ormDb.Close()

	if notFound {
		return nil
	} else {
		return carrentalLocation
	}
}

func (m *CarRentalLocationRepository) Save(carrentalLocation *CarRentalLocation) {

	ormDb := m.GetConnection()

	if carrentalLocation.Id == 0 {
		ormDb.Create(carrentalLocation)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	} else {
		ormDb.Save(carrentalLocation)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	}
}
