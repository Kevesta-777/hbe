package repository

import (
	"time"
)

type UsersTimecount struct {
	UserId       int        `gorm:"primary_key;column:user_id"`
	StatDate     *time.Time `gorm:"primary_key;column:statdate"`
	ActionTypeId int        `gorm:"column:action_type_id"`
	StatCounter  int        `gorm:"column:statcounter"`
	FirstName    string     `gorm:"column:firstname"`
	LastName     string     `gorm:"column:lastname"`
	Email        string     `gorm:"column:email"`
}

func (m *UsersTimecount) TableName() string {
	return "users_timecount"
}

type IUsersTimecountRepository interface {
	ListAll(dateFrom *time.Time, dateTo *time.Time) []*UsersTimecount
}

type UsersTimecountRepository struct {
	BaseRepository
}

func NewUsersTimecountRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UsersTimecountRepository {

	rep := &UsersTimecountRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UsersTimecountRepository) ListAll(dateFrom *time.Time, dateTo *time.Time) []*UsersTimecount {

	ormDb := m.GetConnection()

	var results []*UsersTimecount

	ormDb.Raw(`select users_timecount.user_id, users_timecount.statcounter, users.firstname, users.lastname, users.email from
	(select user_id, sum(statcounter) as statcounter from users_timecount 
	where statdate >= ? and statdate < ? and action_type_id = 1 group by user_id) users_timecount, users
	where users_timecount.user_id = users.id  order by statcounter desc`, &dateFrom, &dateTo).Find(&results)

	return results
}
