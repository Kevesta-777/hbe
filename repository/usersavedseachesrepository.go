package repository

import "time"

type SavedSearch struct {
	Id             int       `gorm:"primary_key;column:id"`
	UserId         int       `gorm:"column:user_id"`
	AutocompleteId int       `gorm:"column:autocomplete_id"`
	Destination    string    `gorm:"column:destination"`
	DateFrom       time.Time `gorm:"column:date_from"`
	DateTo         time.Time `gorm:"column:date_to"`
	RoomsJson      string    `gorm:"column:rooms"`
	ParamsJson     string    `gorm:"column:params"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (m *SavedSearch) TableName() string {
	return "user_searches"
}

type IUserSavedSearchesRepository interface {
	Create(item *SavedSearch) error
	ListByUserId(userId int) []*SavedSearch
	Delete(searchId, userId int) error
}

type UserSavedSearchesRepository struct {
	BaseRepository
}

func NewUserSavedSearchesRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserSavedSearchesRepository {

	rep := &UserSavedSearchesRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserSavedSearchesRepository) ListByUserId(userId int) []*SavedSearch {

	ormDb := m.GetConnection()

	var items []*SavedSearch

	ormDb.Where("user_id = ?", userId).Find(&items)

	return items
}

func (m *UserSavedSearchesRepository) Delete(searchId, userId int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec("delete from user_searches where id = ? and user_id = ?", searchId, userId)

	return err.Error
}

func (m *UserSavedSearchesRepository) Create(item *SavedSearch) error {

	ormDb := m.GetConnection()

	err := ormDb.Create(item)

	return err.Error
}
