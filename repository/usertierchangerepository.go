package repository

import "time"

type UserTierChange struct {
	UserId                 int       `gorm:"primary_key;column:user_id"`
	FromLoyaltyTierLevelId int       `gorm:"column:from_loyalty_tier_level_id"`
	ToLoyaltyTierLevelId   int       `gorm:"column:to_loyalty_tier_level_id"`
	ChangeDate             time.Time `gorm:"column:change_date"`
	ExpirationDate         time.Time `gorm:"column:expiration_date"`
	CreatedAt              time.Time `gorm:"column:created_at"`
}

func (m *UserTierChange) TableName() string {
	return "user_tier_change"
}

type IUserTierChangeRepository interface {
	Get(userId int) *UserTierChange
	Save(item *UserTierChange) *UserTierChange
}

type UserTierChangeRepository struct {
	BaseRepository
}

func NewUserTierChangeRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserTierChangeRepository {

	rep := &UserTierChangeRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserTierChangeRepository) Get(userId int) *UserTierChange {

	ormDb := m.GetConnection()

	var item UserTierChange

	if ormDb.First(&item, userId).RecordNotFound() {
		return nil
	} else {

		return &item
	}
}

func (m *UserTierChangeRepository) Save(item *UserTierChange) *UserTierChange {

	ormDb := m.GetConnection()

	ormDb.Save(item)

	return item

}
