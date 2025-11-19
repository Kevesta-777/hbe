package repository

import (
	"time"
)

type UserProfileExtend struct {
	Id int `gorm:"primary_key;column:id"`

	AgencyId int `gorm:"column:agency_id"`
	UserId   int `gorm:"column:user_id"`

	TravelType        string    `gorm:"column:travel_type"`
	DestinationBook   string    `gorm:"column:destination_book"`
	DestinationTravel string    `gorm:"column:destination_travel"`
	NumberOfBookings  int       `gorm:"column:number_of_bookings"`
	Birthday          time.Time `gorm:"column:birthday"`
	Country           string    `gorm:"column:country"`
	State             string    `gorm:"column:state"`
	Residence         string    `gorm:"column:residence"`
	StageOfCompletion int       `gorm:"column:stage_of_completion"`

	CreatedAt *time.Time `gorm:"column:created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
}

func (m *UserProfileExtend) TableName() string {
	return "user_profile_extend"
}

type State struct {
	Id          int    `gorm:"primary_key;column:id"`
	CountryCode string `gorm:"column:country_code"`
	State       string `gorm:"column:state"`
}

func (m *State) TableName() string {
	return "a_state"
}

type IUserProfileExtendRepository interface {
	Get(userId, agencyId int) *UserProfileExtend
	Save(userProfileExtend *UserProfileExtend) *UserProfileExtend
	ListState(countryCode string) []*State
}

type UserProfileExtendRepository struct {
	BaseRepository
}

func NewUserProfileExtendRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserProfileExtendRepository {

	rep := &UserProfileExtendRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserProfileExtendRepository) Get(userId, agencyId int) *UserProfileExtend {

	ormDb := m.GetConnection()
	u := &UserProfileExtend{}
	err := ormDb.Where("user_id = ? and agency_id = ?", userId, agencyId).First(&u).Error
	if err != nil {
		return nil
	} else {
		return u
	}
}

func (m *UserProfileExtendRepository) Save(userProfileExtend *UserProfileExtend) *UserProfileExtend {

	ormDb := m.GetConnection()

	if userProfileExtend.Id == 0 {
		ormDb.Create(userProfileExtend)
	} else {
		ormDb.Save(userProfileExtend)
	}

	return userProfileExtend

}

func (m *UserProfileExtendRepository) ListState(countryCode string) []*State {

	ormDb := m.GetConnection()

	states := []*State{}
	err := ormDb.Table("a_state").Order("state").Where(`country_code = ?`, countryCode).Find(&states).Error
	if err != nil {
		return nil
	}
	return states
}
