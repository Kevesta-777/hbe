package repository

import (
	"time"
)

type DsHotel struct {
	Id        int       `gorm:"primary_key;column:id"`
	Name      string    `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
	PartnerId int       `gorm:"column:partner_id"`
}

func (m *DsHotel) TableName() string {
	return "ds_hotel"
}

type IDsHotelRepository interface {
	ListAll() []*DsHotel
	Search(searchWord string) []*DsHotel
	Get(id int) *DsHotel
	Save(hotel *DsHotel) *DsHotel
	GetByName(name string) *DsHotel
}

type DsHotelRepository struct {
	BaseRepository
}

func NewDsHotelRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DsHotelRepository {

	rep := &DsHotelRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DsHotelRepository) ListAll() []*DsHotel {

	ormDb := m.GetConnection()

	var results []*DsHotel

	ormDb.Where(`partner_id=1`).Find(&results)

	return results
}

func (m *DsHotelRepository) Search(searchWord string) []*DsHotel {

	ormDb := m.GetConnection()
	var results []*DsHotel
	ormDb.Where(`partner_id=1 and name ilike ?`, "%"+searchWord+"%").Order("name asc").Find(&results)
	return results
}

func (m *DsHotelRepository) Get(id int) *DsHotel {

	ormDb := m.GetConnection()

	var hotel *DsHotel = &DsHotel{}

	ormDb.Where(`id=?`, id).First(&hotel)

	return hotel
}

func (m *DsHotelRepository) GetByName(name string) *DsHotel {

	ormDb := m.GetConnection()

	var hotel *DsHotel = &DsHotel{}

	ormDb.Where(`name=?`, name).First(&hotel)

	return hotel
}

func (m *DsHotelRepository) Save(hotel *DsHotel) *DsHotel {

	ormDb := m.GetConnection()
	currentDsHotel := m.Get(hotel.Id)
	if currentDsHotel == nil {
		ormDb.Create(hotel)
	} else {
		ormDb.Save(hotel)
	}

	return hotel
}
