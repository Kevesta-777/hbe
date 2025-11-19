package repository

import (
	"time"
)

const (
	PeriodTypeIdHour int = 1
	PeriodTypeIdDay int = 2
	PeriodTypeIdWeek int = 3
)

type BdDate struct {
	Id           int       `gorm:"primary_key;column:id"`
	PeriodTypeId int       `gorm:"column:period_type_id"`
	Year         int       `gorm:"column:date_year"`
	Quarter      int       `gorm:"column:date_quarter"`
	Month        int       `gorm:"column:date_month"`
	Day          int       `gorm:"column:date_day"`
	ValueUtc     time.Time `gorm:"column:date_value_utc"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (m *BdDate) TableName() string {
	return "bd_date"
}

type IBdDateRepository interface {
	Create(bdDate *BdDate) error
	Update(bdDate *BdDate) error
	Get(userId int) *BdDate
	ListByPeriodTypeAndFromDate(periodTypeId int, dateFrom time.Time) []*BdDate
}

type BdDateRepository struct {
	BaseRepository
}

func NewBdDateRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BdDateRepository {

	rep := &BdDateRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BdDateRepository) Create(bdDate *BdDate) error {

	ormDb := m.GetConnection()

	return ormDb.Create(bdDate).Error
}

func (m *BdDateRepository) Update(bdDate *BdDate) error {

	ormDb := m.GetConnection()

	return ormDb.Save(bdDate).Error
}

func (m *BdDateRepository) Get(dateId int) *BdDate {
	ormDb := m.GetConnection()

	var bdDate = &BdDate{}

	notFound := ormDb.Where(`id=?`, dateId).First(bdDate).RecordNotFound()

	if notFound {
		return nil
	} else {
		return bdDate
	}
}

func (m *BdDateRepository) ListByPeriodTypeAndFromDate(periodTypeId int, dateFrom time.Time) []*BdDate {

	ormDb := m.GetConnection()

	var bdDates []*BdDate

	ormDb.Where(`period_type_id = ? and date_value_utc >= ?`, periodTypeId, dateFrom).Find(&bdDates)

	return bdDates
}
