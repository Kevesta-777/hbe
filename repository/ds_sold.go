package repository

import (
	"fmt"
	"time"
)

type DsSold struct {
	Id         int       `gorm:"primary_key;column:id"`
	RoomId     int       `gorm:"column:room_id"`
	Date       time.Time `gorm:"column:date"`
	Allotments int       `gorm:"column:allotments"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	// UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (m *DsSold) TableName() string {
	return "ds_sold"
}

type IDsSoldRepository interface {
	ListAll() []*DsSold
	Get(id int) *DsSold
	Save(sold *DsSold) *DsSold
	GetByDateAndRoomId(startTime time.Time, roomId int) *DsSold
}

type DsSoldRepository struct {
	BaseRepository
}

func NewDsSoldRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DsSoldRepository {

	rep := &DsSoldRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DsSoldRepository) ListAll() []*DsSold {

	ormDb := m.GetConnection()

	var results []*DsSold

	ormDb.Find(&results)

	return results
}

func (m *DsSoldRepository) Get(id int) *DsSold {

	ormDb := m.GetConnection()

	var sold *DsSold = &DsSold{}

	ormDb.Where(`id=?`, id).First(&sold)

	return sold
}

func (m *DsSoldRepository) GetByDateAndRoomId(date time.Time, roomId int) *DsSold {

	fmt.Println("GetByDateAndRoomId for sold")
	ormDb := m.GetConnection()

	var sold *DsSold = &DsSold{}

	ormDb.Where(`date=? and room_id=?`, date, roomId).First(&sold)

	return sold
}

func (m *DsSoldRepository) Save(sold *DsSold) *DsSold {

	ormDb := m.GetConnection()
	currentDsSold := m.Get(sold.Id)
	if sold.Id == 0 || currentDsSold == nil {
		ormDb.Create(sold)
	} else {
		ormDb.Save(sold)
	}

	return sold
}
