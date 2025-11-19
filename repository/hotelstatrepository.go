package repository

import "database/sql"

type HotelStat struct {
	HotelId        int `gorm:"primary_key;column:hotel_id"`
	AgenciesBooked int `gorm:"column:agencies_booked"`
	TotalBookings  int `gorm:"column:total_bookings"`
}

func (m *HotelStat) TableName() string {
	return "hotelstat"
}

type HotelProviderStat struct {
	HotelId     int             `gorm:"column:hotel_id"`
	ProviderId  int             `gorm:"column:provider_id"`
	NumSearches int             `gorm:"column:num_searches"`
	MinPrice    sql.NullFloat64 `gorm:"column:min_price"`
}

func (m *HotelProviderStat) TableName() string {
	return "hotelproviderstat"
}

type IHotelStatRepository interface {
	Get(hotelId int) *HotelStat
	ListHotelProviderStat(hotelId int) []*HotelProviderStat
}

type HotelStatRepository struct {
	BaseRepository
}

func NewHotelStatRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelStatRepository {

	rep := &HotelStatRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelStatRepository) Get(hotelId int) *HotelStat {

	ormDb := m.GetConnection()

	var hotelStat HotelStat

	if ormDb.Where(hotelId).First(&hotelStat).RecordNotFound() {
		return nil
	} else {
		return &hotelStat
	}
}

func (m *HotelStatRepository) ListHotelProviderStat(hotelId int) []*HotelProviderStat {

	ormDb := m.GetConnection()

	var hotelProviderStats []*HotelProviderStat

	ormDb.Where("hotel_id=?", hotelId).Find(&hotelProviderStats)

	return hotelProviderStats
}