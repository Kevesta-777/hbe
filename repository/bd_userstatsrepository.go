package repository

import (
	"roomres/utils"
	"time"
)

type UserStats struct {
	UserId              int            `gorm:"primary_key;column:user_id"`
	Last7daysSearches   int            `gorm:"column:last7days_searches"`
	Last21daysSearches  int            `gorm:"column:last21days_searches"`
	Last90daysSearches  int            `gorm:"column:last90days_searches"`
	Last30daysSearches  int            `gorm:"column:last30days_searches"`
	DaysSinceLastSearch int            `gorm:"column:days_since_last_search"`
	LastSearchAt        utils.NullTime `gorm:"column:last_search_at"`
	UpdatedAt           time.Time      `gorm:"column:updated_at"`
}

func (m *UserStats) TableName() string {
	return "users_stats"
}

type IUserStatsRepository interface {
	Create(userStats *UserStats) error
	Update(userStats *UserStats) error
	Get(userId int) *UserStats

	ResetSearches(resetDate time.Time) error

	UpdateBookings(currentDate time.Time) error
	ResetBookings(resetDate time.Time) error
	ResetQuotes(resetDate time.Time) error
}

type UserStatsRepository struct {
	BaseRepository
}

func NewUserStatsRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserStatsRepository {

	rep := &UserStatsRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserStatsRepository) Create(userStats *UserStats) error {

	ormDb := m.GetConnection()

	return ormDb.Create(userStats).Error
}

func (m *UserStatsRepository) Update(userStats *UserStats) error {

	ormDb := m.GetConnection()

	return ormDb.Save(userStats).Error
}

func (m *UserStatsRepository) Get(userId int) *UserStats {
	ormDb := m.GetConnection()

	var userStats = &UserStats{}

	notFound := ormDb.Where(`user_id=?`, userId).First(userStats).RecordNotFound()

	if notFound {
		return nil
	} else {
		return userStats
	}
}

func (m *UserStatsRepository) ResetSearches(resetDate time.Time) error {

	ormDb := m.GetConnection()

	errDb := ormDb.Exec(`
		update users_stats
		set
			last7days_searches = 0,
			last21days_searches = 0,
			last30days_searches = 0,
			last90days_searches = 0
		where updated_at < ? 
		`, resetDate)

	return errDb.Error
}
