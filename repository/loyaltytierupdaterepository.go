package repository

import (
	"time"
)

type UserLoyaltyTierUpdate struct {
	Id           int       `gorm:"primary_key;column:id"`
	UserId       int       `gorm:"column:user_id"`
	FromTierId   int       `gorm:"column:from_tier_id"`
	ToTierId     int       `gorm:"column:to_tier_id"`
	TierUpdateAt time.Time `gorm:"column:tier_update_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (m *UserLoyaltyTierUpdate) TableName() string {
	return "user_loyalty_tier_update"
}

type IUserLoyaltyTierUpdateRepository interface {
	Save(data *UserLoyaltyTierUpdate) *UserLoyaltyTierUpdate
}

type UserLoyaltyTierUpdateRepository struct {
	BaseRepository
}

func NewUserLoyaltyTierUpdateRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserLoyaltyTierUpdateRepository {

	rep := &UserLoyaltyTierUpdateRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserLoyaltyTierUpdateRepository) Save(data *UserLoyaltyTierUpdate) *UserLoyaltyTierUpdate {

	ormDb := m.GetConnection()

	if data.Id == 0 {

		ormDb.Create(data)
	} else {

		ormDb.Save(data)
	}

	return data
}
