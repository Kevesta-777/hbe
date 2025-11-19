package repository

import "time"

const (
	ACTIONID_UNICA_NEW       int = 1
	ACTIONID_UNICA_UPDATE    int = 2
	ACTIONID_UNICA_DELETE    int = 3
	ACTIONID_UNICA_NEW_LIGHT int = 4
	ACTIONID_UNICA_DETAILS   int = 5
	ACTIONID_UNICA_UPDATE_LIGHT int = 6
)

const (
	ACTION_TIMESTAMP_ZERO_OFFSET int = 0
)

type ActionTimestamp struct {
	Id                        int       `gorm:"primary_key;column:id"`
	ActionId                  int       `gorm:"column:action_id"`
	ObjectCode                string    `gorm:"column:object_code"`
	LastActionTimestamp       time.Time `gorm:"column:last_action_timestamp"`
	LastActionTimestampOffset int       `gorm:"column:last_action_timestamp_offset"`
}

func (m *ActionTimestamp) TableName() string {
	return "actiontimestamp"
}

type IActionTimestampRepository interface {
	GetLastActionTimestamp(actionId int) *ActionTimestamp
	Save(item *ActionTimestamp) error
}

type ActionTimestampRepository struct {
	BaseRepository
}

func NewActionTimestampRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ActionTimestampRepository {

	rep := &ActionTimestampRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ActionTimestampRepository) GetLastActionTimestamp(actionId int) *ActionTimestamp {

	ormDb := m.GetConnection()

	result := &ActionTimestamp{}

	notFound := ormDb.Raw(`select * from actiontimestamp where action_id = ?`, actionId).First(result).RecordNotFound()

	if notFound {
		return nil
	}

	return result
}

func (m *ActionTimestampRepository) Save(data *ActionTimestamp) error {

	ormDb := m.GetConnection()

	var temp ActionTimestamp
	return ormDb.Where(&ActionTimestamp{
		ActionId:   data.ActionId,
		ObjectCode: data.ObjectCode,
	}).Assign(data).FirstOrCreate(&temp).Error
}
