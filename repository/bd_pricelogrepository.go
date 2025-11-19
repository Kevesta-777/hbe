package repository

import (
	"database/sql"
	"time"
	"log"
)

type PriceLog struct {
	Id            int64          `gorm:"column:id"`
	ProfileId     int            `gorm:"column:profile_id"`
	AgencyId      int            `gorm:"column:agency_id"`
	UserId        int            `gorm:"column:user_id"`
	ActionId      sql.NullString `gorm:"column:action_id"`
	RequestedAt   time.Time      `gorm:"column:requested_at"`
	RequestTypeId int            `gorm:"column:request_type_id"`
	CheckIn       time.Time      `gorm:"column:check_in"`
	CheckOut      time.Time      `gorm:"column:check_out"`
	PriceDetails  string         `gorm:"column:price_details"`
	CreatedAt     time.Time      `gorm:"column:created_at"`
}

func (m *PriceLog) TableName() string {
	return "pricelog"
}

type IPriceLogRepository interface {
	Create(priceLog *PriceLog) error
	ListShortCreatedAtFrom(logItemsChannel chan *PriceLog, stopChannel chan bool, createdAtFrom time.Time)
	ListByRequestTypeIdCreatedAtFrom(logItemsChannel chan *PriceLog, stopChannel chan bool, requestTypeIds []int, createdAtFrom time.Time)
}

type PriceLogRepository struct {
	BaseRepository
}

func NewPriceLogRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *PriceLogRepository {

	rep := &PriceLogRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *PriceLogRepository) Create(priceLog *PriceLog) error {

	ormDb := m.GetConnection()

	return ormDb.Save(priceLog).Error
}


func (m *PriceLogRepository) ListShortCreatedAtFrom(logItemsChannel chan *PriceLog, stopChannel chan bool, createdAtFrom time.Time) {


	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`select user_id, action_id, requested_at, request_type_id, created_at from pricelog where created_at >= ?`, createdAtFrom).Rows()

	if err != nil {
		log.Print(err)
		stopChannel <- true
		return
	}

	defer rows.Close()

	for rows.Next() {

		var priceLog PriceLog

		err1 := ormDb.ScanRows(rows, &priceLog)

		if err1 != nil {
			log.Print(err1)
			stopChannel <- true
			return
		}

		logItemsChannel <- &priceLog
	}

	stopChannel <- true
}


func (m *PriceLogRepository) ListByRequestTypeIdCreatedAtFrom(logItemsChannel chan *PriceLog, stopChannel chan bool, requestTypeIds []int, createdAtFrom time.Time) {

	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`select * from pricelog where request_type_id in (?) and created_at >= ? order by created_at`, requestTypeIds, createdAtFrom).Rows()

	if err != nil {
		log.Print(err)
		stopChannel <- true
		return
	}

	defer rows.Close()

	for rows.Next() {

		var priceLog PriceLog

		err1 := ormDb.ScanRows(rows, &priceLog)

		if err1 != nil {
			log.Print(err1)
			stopChannel <- true
			return
		}

		logItemsChannel <- &priceLog
	}

	stopChannel <- true
}