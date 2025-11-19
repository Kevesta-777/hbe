package repository

import (
	"database/sql"
	"log"
	"time"
)

type ProviderActivityLog struct {
	Id          int64          `gorm:"column:id"`
	AgencyId    int            `gorm:"column:agency_id"`
	UserId      int            `gorm:"column:user_id"`
	LogTypeId   int            `gorm:"column:log_type_id"`
	ProviderId  int            `gorm:"column:provider_id"`
	ActionId    sql.NullString `gorm:"column:action_id"`
	GeneratedAt time.Time      `gorm:"column:generated_at"`
	LogData     string         `gorm:"column:log_data"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
}

func (m *ProviderActivityLog) TableName() string {
	return "provideractivitylog"
}

type IProviderActivityLogRepository interface {
	Create(providerActivityLog *ProviderActivityLog) error
	ListShortCreatedAtFrom(logItemsChannel chan *ProviderActivityLog, stopChannel chan bool, createdAtFrom time.Time)
	ListByLogTypeIdCreatedAtFrom(logItemsChannel chan *ProviderActivityLog, stopChannel chan bool, logTypeIds []int, createdAtFrom time.Time)
	ListByActionId(actionId string, providerId int) []*ProviderActivityLog
}

type ProviderActivityLogRepository struct {
	BaseRepository
}

func NewProviderActivityLogRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProviderActivityLogRepository {

	rep := &ProviderActivityLogRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProviderActivityLogRepository) Create(providerActivityLog *ProviderActivityLog) error {

	ormDb := m.GetConnection()

	return ormDb.Save(providerActivityLog).Error
}

func (m *ProviderActivityLogRepository) ListShortCreatedAtFrom(logItemsChannel chan *ProviderActivityLog, stopChannel chan bool, createdAtFrom time.Time) {

	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`select user_id, agency_id, action_id, generated_at, log_type_id, log_data, created_at from provideractivitylog where created_at >= ?`, createdAtFrom).Rows()

	if err != nil {
		log.Print(err)
		stopChannel <- true
		return
	}

	defer rows.Close()

	for rows.Next() {

		var providerActivityLog ProviderActivityLog

		err1 := ormDb.ScanRows(rows, &providerActivityLog)

		if err1 != nil {
			log.Print(err1)
			stopChannel <- true
			return
		}

		logItemsChannel <- &providerActivityLog
	}

	stopChannel <- true
}

func (m *ProviderActivityLogRepository) ListByLogTypeIdCreatedAtFrom(logItemsChannel chan *ProviderActivityLog, stopChannel chan bool, logTypeIds []int, createdAtFrom time.Time) {

	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`select * from provideractivitylog where log_type_id in (?) and created_at >= ? order by created_at`, logTypeIds, createdAtFrom).Rows()

	if err != nil {
		log.Print(err)
		stopChannel <- true
		return
	}

	defer rows.Close()

	for rows.Next() {

		var providerActivityLog ProviderActivityLog

		err1 := ormDb.ScanRows(rows, &providerActivityLog)

		if err1 != nil {
			log.Print(err1)
			stopChannel <- true
			return
		}

		logItemsChannel <- &providerActivityLog
	}

	stopChannel <- true
}

func (m *ProviderActivityLogRepository) ListByActionId(actionId string, providerId int) []*ProviderActivityLog {

	ormDb := m.GetConnection()
	providerActivitylogs := []*ProviderActivityLog{}
	ormDb.Raw(`
		select 
			generated_at,
			log_data,
			provider_id,
			log_type_id
		from provideractivitylog
		where action_id = ? and provider_id = ?
		`, actionId, providerId).Find(&providerActivitylogs)

	return providerActivitylogs

}
