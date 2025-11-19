package repository

import (
	"time"
)

type DsRate struct {
	Id              int       `gorm:"primary_key;column:id"`
	RoomId          int       `gorm:"column:room_id"`
	Los             int       `gorm:"column:los"`
	DateFrom        time.Time `gorm:"column:date_from"`
	DateTo          time.Time `gorm:"column:date_to"`
	Rate            int       `gorm:"column:rate"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
	Meal            bool      `gorm:"column:meal"`
	Flexible        bool      `gorm:"column:flexible"`
	MealPremium     int       `gorm:"column:meal_premium"`
	FlexiblePremium int       `gorm:"column:flexible_premium"`
}

func (m *DsRate) TableName() string {
	return "ds_rate"
}

type IDsRateRepository interface {
	ListAll() []*DsRate
	Get(id int) *DsRate
	Save(rate *DsRate) *DsRate
	GetByDateAndRoomId(startTime time.Time, roomId int) *DsRate
	ListByHotelIdsAndDates(partnerId int, hotelIds []int, dateFrom, dateTo time.Time, los int) []*DsRate
	ListByHotelIdRoomIdsAndDates(partnerId int, hotelId int, roomIds []int, dateFrom, dateTo time.Time, los int) []*DsRate
}

type DsRateRepository struct {
	BaseRepository
}

func NewDsRateRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DsRateRepository {

	rep := &DsRateRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DsRateRepository) ListAll() []*DsRate {

	ormDb := m.GetConnection()

	var results []*DsRate

	ormDb.Find(&results)

	return results
}

func (m *DsRateRepository) Get(id int) *DsRate {

	ormDb := m.GetConnection()

	var rate *DsRate = &DsRate{}

	ormDb.Where(`id=?`, id).First(&rate)

	return rate
}

func (m *DsRateRepository) GetByDateAndRoomId(startTime time.Time, roomId int) *DsRate {

	ormDb := m.GetConnection()

	var rate *DsRate = &DsRate{}

	ormDb.Where(`date_from=? and room_id=?`, startTime, roomId).First(&rate)

	return rate
}

func (m *DsRateRepository) Save(rate *DsRate) *DsRate {

	ormDb := m.GetConnection()
	currentDsRate := m.Get(rate.Id)
	if rate.Id == 0 || currentDsRate == nil {
		ormDb.Create(rate)
	} else {
		ormDb.Save(rate)
	}

	return rate
}

func (m *DsRateRepository) ListByHotelIdsAndDates(partnerId int, hotelIds []int, dateFrom, dateTo time.Time, los int) []*DsRate {

	ormDb := m.GetConnection()

	var rates []*DsRate

	/*
		ormDb.Raw(
			`
			select r.*
			from ds_rate r
				join ds_room rm on r.room_id = rm.id
			where rm.partner_id = ? and rm.hotel_id in (?) and rm.closed is null and
				  (? between r.date_from and r.date_to or ? between r.date_from and r.date_to) and
				  r.los <= ?
			`, partnerId, hotelIds, dateFrom, dateTo, los).Find(&rates)

	*/

	ormDb.Raw(
		`
		select r.*
		from ds_rate r
			join ds_room rm on r.room_id = rm.id
		where rm.partner_id = ? and rm.hotel_id in (?) and rm.closed is null and
			  (r.date_from between ? and ?) and
			  r.los <= ?
	`, partnerId, hotelIds, dateFrom, dateTo, los).Find(&rates)

	return rates
}

func (m *DsRateRepository) ListByHotelIdRoomIdsAndDates(partnerId int, hotelId int, roomIds []int, dateFrom, dateTo time.Time, los int) []*DsRate {

	ormDb := m.GetConnection()

	var rates []*DsRate

	/*
		ormDb.Raw(
			`
			select r.*
			from ds_rate r
				join ds_room rm on r.room_id = rm.id
			where rm.partner_id = ? and rm.hotel_id = ? and rm.id in (?) and rm.closed is null and
				  (? between r.date_from and r.date_to or ? between r.date_from and r.date_to) and
				  r.los <= ?
			`, partnerId, hotelId, roomIds, dateFrom, dateTo, los).Find(&rates)
	*/

	ormDb.Raw(
		`
		select r.*
		from ds_rate r
			join ds_room rm on r.room_id = rm.id
		where rm.partner_id = ? and rm.hotel_id = ? and rm.id in (?) and rm.closed is null and
			  (r.date_from between ? and ?) and
			  r.los <= ?
	`, partnerId, hotelId, roomIds, dateFrom, dateTo, los).Find(&rates)

	return rates
}
