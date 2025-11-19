package repository

import (
	"time"
)

type UserEventTracker struct {
	Id           int       `gorm:"column:id"`
	AgencyId     int       `gorm:"column:agency_id"`
	UserId       int       `gorm:"column:user_id"`
	EventTypeId  int       `gorm:"column:event_type_id"`
	EventDetails string    `gorm:"column:event_details"`
	ObjectId     int       `gorm:"column:object_id"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (m *UserEventTracker) TableName() string {
	return "usereventracker"
}

type IUserEventTrackerRepository interface {
	List() []*UserEventTracker
	Get(id int) *UserEventTracker
	Create(userEventTracker *UserEventTracker) *UserEventTracker
	Update(userEventTracker *UserEventTracker) *UserEventTracker
	Delete(id int) error
}

type UserEventTrackerRepository struct {
	BaseRepository
}

func NewUserEventTrackerRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserEventTrackerRepository {

	rep := &UserEventTrackerRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserEventTrackerRepository) List() []*UserEventTracker {

	db := m.GetConnection()

	var userEventTrackers []*UserEventTracker

	db.Find(&userEventTrackers)

	return userEventTrackers
}

func (m *UserEventTrackerRepository) Get(id int) *UserEventTracker {
	ormDb := m.GetConnection()

	userEventTracker := &UserEventTracker{}

	notFound := ormDb.Where(`id = ?`, id).Scan(userEventTracker).RecordNotFound()

	if notFound {
		return nil
	} else {
		return userEventTracker
	}
}

func (m *UserEventTrackerRepository) Create(userEventTracker *UserEventTracker) *UserEventTracker {

	ormDb := m.GetConnection()

	ormDb.Model(UserEventTracker{}).Create(&userEventTracker)

	return userEventTracker
}

func (m *UserEventTrackerRepository) Update(userEventTracker *UserEventTracker) *UserEventTracker {

	ormDb := m.GetConnection()

	ormDb.Model(UserEventTracker{}).Save(&userEventTracker)

	return userEventTracker
}

func (m *UserEventTrackerRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &UserEventTracker{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}
