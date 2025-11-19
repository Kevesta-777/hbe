package repository

import (
	"log"
	"time"
	//"github.com/jinzhu/gorm"
)

type RptDate struct {
	Id           int       `gorm:"primary_key;column:id"`
	PeriodTypeId int       `gorm:"column:period_type_id"`
	DateValue    time.Time `gorm:"column:date_value"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (m *RptDate) TableName() string {
	return "rpt_date"
}

type IRptDateRepository interface {
	Get(id int) *RptDate
	Save(RptDate *RptDate)
	Search(dateStr string) []*RptDate
	GetAll() []*RptDate
}

type RptDateRepository struct {
	BaseRepository
}

func NewRptDateRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RptDateRepository {

	rep := &RptDateRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RptDateRepository) Search(dateStr string) []*RptDate {

	ormDb := m.GetConnection()

	var results []*RptDate

	ormDb.Raw(`select * from rpt_date
			where date_value <= ?
			order by date_value desc
			limit 2`,
		dateStr).Find(&results)

	return results
}

func (m *RptDateRepository) GetAll() []*RptDate {

	ormDb := m.GetConnection()

	var results []*RptDate

	ormDb.Raw(`select * from rpt_date
			order by date_value`).Find(&results)

	return results
}

func (m *RptDateRepository) Get(id int) *RptDate {

	ormDb := m.GetConnection()

	var ret *RptDate = &RptDate{}

	notFound := ormDb.Where("Id=?", id).First(ret).RecordNotFound()

	//defer ormDb.Close()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *RptDateRepository) Save(rptDate *RptDate) {

	ormDb := m.GetConnection()

	if rptDate.Id == 0 {
		ormDb.Create(rptDate)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	} else {
		ormDb.Save(rptDate)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	}
}
