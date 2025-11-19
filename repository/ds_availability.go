package repository

import (
	"time"
)

type DsAvailability struct {
	Id         int       `gorm:"primary_key;column:id"`
	RoomId     int       `gorm:"column:room_id"`
	Date       time.Time `gorm:"column:date"`
	Allotments int       `gorm:"column:allotments"`
	StopSell   bool      `gorm:"column:stop_sell"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (m *DsAvailability) TableName() string {
	return "ds_availability"
}

type IDsAvailabilityRepository interface {
	ListAll() []*DsAvailability
	Get(id int) *DsAvailability
	Save(availability *DsAvailability) *DsAvailability
	GetByDateAndRoomId(date time.Time, roomId int) *DsAvailability
	ListByHotelIdsAndDates(partnerId int, hotelIds []int, dateFrom, dateTo time.Time) []*DsAvailability
	ListByHotelIdRoomIdAndDates(partnerId int, hotelId int, roomIds []int, dateFrom, dateTo time.Time) []*DsAvailability
}

type DsAvailabilityRepository struct {
	BaseRepository
}

func NewDsAvailabilityRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DsAvailabilityRepository {

	rep := &DsAvailabilityRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DsAvailabilityRepository) GetByDateAndRoomId(date time.Time, roomId int) *DsAvailability {

	ormDb := m.GetConnection()

	var availability *DsAvailability = &DsAvailability{}

	ormDb.Where(`date=? and room_id=?`, date, roomId).First(&availability)

	return availability
}

func (m *DsAvailabilityRepository) ListAll() []*DsAvailability {

	ormDb := m.GetConnection()

	var results []*DsAvailability

	ormDb.Find(&results)

	return results
}

func (m *DsAvailabilityRepository) Get(id int) *DsAvailability {

	ormDb := m.GetConnection()

	var availability *DsAvailability = &DsAvailability{}

	ormDb.Where(`id=?`, id).First(&availability)

	return availability
}

func (m *DsAvailabilityRepository) Save(availability *DsAvailability) *DsAvailability {

	ormDb := m.GetConnection()
	currentDsAvailability := m.Get(availability.Id)
	if currentDsAvailability == nil || availability.Id == 0 {
		ormDb.Create(availability)
	} else {
		ormDb.Save(availability)
	}

	return currentDsAvailability
}

func (m *DsAvailabilityRepository) ListByHotelIdsAndDates(partnerId int, hotelIds []int, dateFrom, dateTo time.Time) []*DsAvailability {

	ormDb := m.GetConnection()

	var allotments []*DsAvailability

	ormDb.Raw(
		`
		select
			a.id,
			a.room_id,
			a.date,
			a.allotments - coalesce(a_u.allotments, 0) - coalesce(sold.allotments, 0) as allotments,
			a.stop_sell,
			a.created_at,
			a.updated_at
		from ds_availability a
			join ds_room rm on a.room_id = rm.id
			left outer join 
				(
					select
						a_u.room_id,
						a_u.date,
						sum(a_u.allotments) as allotments
					from ds_availability_used a_u
						join ds_room rm on a_u.room_id = rm.id
					where rm.partner_id = ? and a_u.released_at is null and rm.hotel_id in (?) and a_u.date between ? and ?
					group by
						a_u.room_id,
						a_u.date
				) a_u on a.room_id = a_u.room_id and a.date = a_u.date
			left outer join 
				(
					select
						sold.room_id,
						sold.date,
						sum(sold.allotments) as allotments
					from ds_sold sold
						join ds_room rm on sold.room_id = rm.id
					where rm.partner_id = ? and rm.hotel_id in (?) and sold.date between ? and ?
					group by
						sold.room_id,
						sold.date
				) sold on a.room_id = sold.room_id and a.date = sold.date
		where rm.partner_id = ? and rm.hotel_id in (?) and not a.stop_sell and
			a.date between ? and ?
		`, partnerId, hotelIds, dateFrom, dateTo, partnerId, hotelIds, dateFrom, dateTo, partnerId, hotelIds, dateFrom, dateTo,
	).Find(&allotments)

	return allotments
}

func (m *DsAvailabilityRepository) ListByHotelIdRoomIdAndDates(partnerId int, hotelId int, roomIds []int, dateFrom, dateTo time.Time) []*DsAvailability {

	ormDb := m.GetConnection()

	var allotments []*DsAvailability

	ormDb.Raw(
		`
		select
			a.id,
			a.room_id,
			a.date,
			a.allotments - coalesce(a_u.allotments, 0) - coalesce(sold.allotments, 0) as allotments,
			a.stop_sell,
			a.created_at,
			a.updated_at
		from ds_availability a
			join ds_room rm on a.room_id = rm.id
			left outer join 
				(
					select
						a_u.room_id,
						a_u.date,
						sum(a_u.allotments) as allotments
					from ds_availability_used a_u
						join ds_room rm on a_u.room_id = rm.id
					where rm.partner_id = ? and a_u.released_at is null and rm.hotel_id = ? and a_u.room_id in (?) and a_u.date between ? and ?
					group by
						a_u.room_id,
						a_u.date
				) a_u on a.room_id = a_u.room_id and a.date = a_u.date
			left outer join 
				(
					select
						sold.room_id,
						sold.date,
						sum(sold.allotments) as allotments
					from ds_sold sold
						join ds_room rm on sold.room_id = rm.id
					where rm.partner_id = ? and rm.hotel_id = ? and sold.room_id in (?) and sold.date between ? and ?
					group by
						sold.room_id,
						sold.date
				) sold on a.room_id = sold.room_id and a.date = sold.date
		where rm.partner_id = ? and rm.hotel_id = ? and rm.id in (?) and not a.stop_sell and
			a.date between ? and ?
		`, partnerId, hotelId, roomIds, dateFrom, dateTo, partnerId, hotelId, roomIds, dateFrom, dateTo, partnerId, hotelId, roomIds, dateFrom, dateTo,
	).Find(&allotments)

	return allotments
}
