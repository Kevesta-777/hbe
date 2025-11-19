package repository

import "time"

type HotelCollection struct {
	HotelId          int       `gorm:"primary_key;column:hotel_id"`
	BasicInfoJson    string    `gorm:"column:basic_info"`
	FacilityInfoJson string    `gorm:"column:facility_info"`
	SearchInfoJson   string    `gorm:"column:search_info"`
	UpdatedAt        time.Time `gorm:"column:updated_at"`
}

func (m *HotelCollection) TableName() string {
	return "hotelcollection"
}

type IHotelCollectionRepository interface {
	Save(item *HotelCollection) *HotelCollection
	Get(hotelId int) *HotelCollection

	ListSearchInfoStatsBookingConfirmed() []*SearchInfoStats
	ListSearchInfoStatsBookingAll() []*SearchInfoStats
}

type HotelCollectionRepository struct {
	BaseRepository
}

func NewHotelCollectionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelCollectionRepository {

	rep := &HotelCollectionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelCollectionRepository) Save(item *HotelCollection) *HotelCollection {

	ormDb := m.GetConnection()

	ormDb.Save(item)

	return item
}

func (m *HotelCollectionRepository) Get(hotelId int) *HotelCollection {

	ormDb := m.GetConnection()

	var items []*HotelCollection

	ormDb.Where("hotel_id = ?", hotelId).Find(&items)

	if len(items) > 0 {
		return items[0]
	}

	return nil
}
