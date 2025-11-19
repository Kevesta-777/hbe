package repository

import (
	"roomres/utils"
	"time"
)

const (
	DSLongStayDays int = 7
)

type DsRoom struct {
	Id                            int            `gorm:"primary_key;column:id"`
	PartnerId                     int            `gorm:"column:partner_id"`
	HotelId                       int            `gorm:"column:hotel_id"`
	MaxAdults                     int            `gorm:"column:max_adults"`
	MaxChildren                   int            `gorm:"column:max_children"`
	MaxOccupancy                  int            `gorm:"column:max_occupancy"`
	MealName                      string         `gorm:"column:meal_name"`
	CancellationDeadlineThreshold int            `gorm:"column:cancellation_deadline_threshold"`
	Code                          string         `gorm:"column:code"`
	Name                          string         `gorm:"column:name"`
	CreatedAt                     time.Time      `gorm:"column:created_at"`
	UpdatedAt                     time.Time      `gorm:"column:updated_at"`
	Closed                        utils.NullTime `gorm:"column:closed"`
	ChildAgePolicy                int            `gorm:"column:child_age_policy"`
	RoomDetailJson                string         `gorm:"column:room_details"`
	MinStay                       int            `gorm:"column:min_stay"`
	LongStayDiscount              int            `gorm:"column:long_stay_discount"`
	RoomNote                      string         `gorm:"column:room_note"`
}

type DsRoomDetail struct {
	Id                            int            `gorm:"column:room_id"`
	PartnerId                     int            `gorm:"column:partner_id"`
	HotelId                       int            `gorm:"column:hotel_id"`
	MaxAdults                     int            `gorm:"column:max_adults"`
	MaxChildren                   int            `gorm:"column:max_children"`
	MaxOccupancy                  int            `gorm:"column:max_occupancy"`
	Available                     int            `gorm:"column:available"`
	Meal                          bool           `gorm:"column:meal"`
	MealName                      string         `gorm:"column:meal_name"`
	CancellationDeadlineThreshold int            `gorm:"column:cancellation_deadline_threshold"`
	Code                          string         `gorm:"column:code"`
	Date                          time.Time      `gorm:"column:date"`
	Name                          string         `gorm:"column:name"`
	CreatedAt                     time.Time      `gorm:"column:created_at"`
	UpdatedAt                     time.Time      `gorm:"column:updated_at"`
	Flexible                      bool           `gorm:"column:flexible"`
	MealPremium                   int            `gorm:"column:meal_premium"`
	Rate                          int            `gorm:"column:rate"`
	FlexiblePremium               int            `gorm:"column:flexible_premium"`
	Closed                        utils.NullTime `gorm:"column:closed"`
	AvailabilityId                int            `gorm:"column:availability_id"`
	RateId                        int            `gorm:"column:rate_id"`
	Allotments                    int            `gorm:"column:allotments"`
	Sold                          int            `gorm:"column:sold"`
}

func (m *DsRoom) TableName() string {
	return "ds_room"
}

type IDsRoomRepository interface {
	ListAll() []*DsRoom
	Get(id int) *DsRoom
	Save(room *DsRoom) *DsRoom
	GetByHotelAndName(hotelId int, roomName string) *DsRoom
	ListByHotelIds(partnerId int, hotelIds []int) []*DsRoom
	ListByHotelId(hotelId int) []*DsRoom
	ListByHotelIdRoomIds(partnerId int, hotelId int, roomIds []int) []*DsRoom
	//GetRoomDetails(roomId int, startDate time.Time, endDate time.Time) []*DsRoomDetail
	GetRoomDetailsByMonth(roomId int, selectedYear int, selectedMonth int) []*DsRoomDetail
	GetAllRoomDetails(roomId int) []*DsRoomDetail
}

type DsRoomRepository struct {
	BaseRepository
}

func NewDsRoomRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DsRoomRepository {

	rep := &DsRoomRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DsRoomRepository) ListAll() []*DsRoom {

	ormDb := m.GetConnection()

	var results []*DsRoom

	ormDb.Find(&results)

	return results
}

func (m *DsRoomRepository) Get(id int) *DsRoom {

	ormDb := m.GetConnection()

	var room *DsRoom = &DsRoom{}

	ormDb.Where(`id=?`, id).First(&room)

	return room
}

func (m *DsRoomRepository) GetByHotelAndName(hotelId int, roomName string) *DsRoom {

	ormDb := m.GetConnection()

	var room *DsRoom = &DsRoom{}
	ormDb.Where(`hotel_id=? and name=?`, hotelId, roomName).First(&room)

	return room
}
func (m *DsRoomRepository) GetAllRoomDetails(roomId int) []*DsRoomDetail {

	ormDb := m.GetConnection()

	var roomDetails []*DsRoomDetail

	/*
		ormDb.Raw(`
			select
				ds_rate.room_id,
				ds_availability.date,
				ds_availability.allotments - coalesce(a_u.allotments, 0) - coalesce(sold.allotments, 0) as available,
				sold.allotments as sold,
				ds_availability.allotments,
				ds_availability.id as availability_id,
				ds_rate.id as rate_id,
				ds_rate.date_from ,
				ds_rate.date_to,
				ds_rate.meal ,
				ds_rate.rate ,
				ds_rate.flexible ,
				ds_rate.meal_premium ,
				ds_rate.flexible_premium
			from ds_availability
			inner join ds_rate on ds_rate.room_id = ds_availability.room_id and  ds_rate.date_from = ds_availability.date
			left outer join ds_availability_used a_u on ds_rate.room_id = a_u.room_id and ds_availability.date = a_u.date
			left outer join ds_sold sold on ds_rate.room_id = sold.room_id and ds_availability.date = sold.date
			where ds_rate.room_id = ?
			order by ds_availability.date
			`, roomId).Find(&roomDetails)*/

	ormDb.Raw(
		`
		select
			ds_rate.room_id,
			ds_availability.date,
			ds_availability.allotments - coalesce(a_u.allotments, 0) - coalesce(sold.allotments, 0) as available,
			coalesce(sold.allotments, 0) + coalesce(a_u.allotments, 0) as sold,
			ds_availability.allotments,
			ds_availability.id as availability_id,
			ds_rate.id as rate_id,
			ds_rate.date_from ,
			ds_rate.date_to,
			ds_rate.meal ,
			ds_rate.rate ,
			ds_rate.flexible ,
			ds_rate.meal_premium ,
			ds_rate.flexible_premium
		from ds_availability
            inner join ds_rate on ds_rate.room_id = ds_availability.room_id and  ds_rate.date_from = ds_availability.date
            left outer join
                (
                    select
                        a_u.room_id,
                        a_u.date,
                        sum(a_u.allotments) as allotments
                    from ds_availability_used a_u
                        join ds_room rm on a_u.room_id = rm.id
                    where a_u.released_at is null and a_u.room_id = ?
                    group by
                        a_u.room_id,
                        a_u.date
                ) a_u on ds_availability.room_id = a_u.room_id and ds_availability.date = a_u.date
			left outer join
                (
                    select
                        sold.room_id,
                        sold.date,
                        sum(sold.allotments) as allotments
                    from ds_sold sold
                        join ds_room rm on sold.room_id = rm.id
                    where sold.room_id = ?
                    group by
                        sold.room_id,
                        sold.date
                ) sold on ds_availability.room_id = sold.room_id and ds_availability.date = sold.date
		where ds_rate.room_id = ?
		order by ds_availability.date
	`, roomId, roomId, roomId).Find(&roomDetails)

	return roomDetails

}

/*
func (m *DsRoomRepository) GetRoomDetails(roomId int, startDate time.Time, endDate time.Time) []*DsRoomDetail {

	ormDb := m.GetConnection()
	var roomDetails []*DsRoomDetail
	ormDb.Raw(
		`select
			month_dates.date,
			ds_availability.allotments,
			ds_availability.id as availability_id,
			ds_rate.room_id,
			ds_rate.id as rate_id,
			ds_rate.date_from ,
			ds_rate.date_to,
			ds_rate.meal ,
			ds_rate.rate ,
			ds_rate.flexible ,
			ds_rate.meal_premium ,
			ds_rate.flexible_premium
		from (
				SELECT date_trunc('day', dd):: date as date
				FROM generate_series
					( ?::timestamp
					, ?::timestamp
					, '1 day'::interval) dd
			) month_dates left outer join ds_availability on ds_availability.date = month_dates.date
			left outer join ds_rate on ds_rate.room_id = ds_availability.room_id and  ds_rate.date_from = ds_availability.date
			left outer join
                (
                    select
                        a_u.room_id,
                        a_u.date,
                        sum(a_u.allotments) as allotments
                    from ds_availability_used a_u
                        join ds_room rm on a_u.room_id = rm.id
                    where a_u.released_at is null and a_u.room_id = ?
                    group by
                        a_u.room_id,
                        a_u.date
                ) a_u on ds_availability.room_id = a_u.room_id and ds_availability.date = a_u.date
			left outer join
                (
                    select
                        sold.room_id,
                        sold.date,
                        sum(sold.allotments) as allotments
                    from ds_sold sold
                        join ds_room rm on sold.room_id = rm.id
                    where sold.room_id = ?
                    group by
                        sold.room_id,
                        sold.date
                ) sold on ds_availability.room_id = sold.room_id and ds_availability.date = sold.date
		where (ds_rate.room_id = ? or ds_rate.room_id is null) and ((ds_rate.date_from >= ? and ds_rate.date_from <= ?) or ds_rate.date_from is null)
		order by ds_availability.date
	`, startDate, endDate, roomId, roomId, roomId, startDate, endDate).Find(&roomDetails)

	return roomDetails

}

*/

func (m *DsRoomRepository) GetRoomDetailsByMonth(roomId int, selectedYear int, selectedMonth int) []*DsRoomDetail {
	now := time.Now()
	currentLocation := now.Location()
	startDate := time.Date(selectedYear, time.Month(selectedMonth), 1, 0, 0, 0, 0, currentLocation)
	endDate := startDate.AddDate(0, 1, -1)

	ormDb := m.GetConnection()
	var roomDetails []*DsRoomDetail
	ormDb.Raw(
		`select
			month_dates.date,
			ds_availability.allotments,
			ds_availability.id as availability_id,
			ds_rate.room_id,
			ds_rate.id as rate_id,
			ds_rate.date_from ,
			ds_rate.date_to,
			ds_rate.meal ,
			ds_rate.rate ,
			ds_rate.flexible ,
			ds_rate.meal_premium ,
			ds_rate.flexible_premium,

			coalesce(ds_availability.allotments, 0) - coalesce(a_u.allotments, 0) - coalesce(sold.allotments, 0) as available,
			coalesce(sold.allotments, 0) + coalesce(a_u.allotments, 0) as sold
		from (
				SELECT date_trunc('day', dd):: date as date
				FROM generate_series
					( ?::date
					, ?::date
					, '1 day'::interval) dd
			) month_dates 
			left outer join ds_availability on ds_availability.date = month_dates.date and ds_availability.room_id = ?
			left outer join ds_rate on ds_rate.date_from = month_dates.date and  ds_rate.room_id = ?
			left outer join
				(
					select
						a_u.room_id,
						a_u.date,
						sum(a_u.allotments) as allotments
					from ds_availability_used a_u
						join ds_room rm on a_u.room_id = rm.id
					where a_u.released_at is null and a_u.room_id = ?
					group by
						a_u.room_id,
						a_u.date
				) a_u on ds_availability.room_id = a_u.room_id and ds_availability.date = a_u.date
			left outer join
				(
					select
						sold.room_id,
						sold.date,
						sum(sold.allotments) as allotments
					from ds_sold sold
						join ds_room rm on sold.room_id = rm.id
					where sold.room_id = ?
					group by
						sold.room_id,
						sold.date
				) sold on ds_availability.room_id = sold.room_id and ds_availability.date = sold.date
		order by month_dates.date
	`, startDate.Format(utils.LayoutYYYYMMDD), endDate.Format(utils.LayoutYYYYMMDD), roomId, roomId, roomId, roomId).Find(&roomDetails)

	return roomDetails
}

func (m *DsRoomRepository) Save(room *DsRoom) *DsRoom {

	ormDb := m.GetConnection()

	if room.Id == 0 {
		ormDb.Create(room)
	} else {
		ormDb.Save(room)
	}
	currentRoom := m.Get(room.Id)
	return currentRoom
}

func (m *DsRoomRepository) ListByHotelIds(partnerId int, hotelIds []int) []*DsRoom {

	ormDb := m.GetConnection()

	var rooms []*DsRoom

	ormDb.Where("partner_id = ? and hotel_id in (?) and closed is null", partnerId, hotelIds).Find(&rooms)

	return rooms
}

func (m *DsRoomRepository) ListByHotelIdRoomIds(partnerId int, hotelId int, roomIds []int) []*DsRoom {

	ormDb := m.GetConnection()

	var rooms []*DsRoom

	ormDb.Where("partner_id = ? and hotel_id = ? and id in (?) and closed is null", partnerId, hotelId, roomIds).Find(&rooms)

	return rooms
}

func (m *DsRoomRepository) ListByHotelId(hotelId int) []*DsRoom {

	ormDb := m.GetConnection()

	var rooms []*DsRoom

	ormDb.Where("hotel_id = ?", hotelId).Order("name asc").Find(&rooms)

	return rooms
}
