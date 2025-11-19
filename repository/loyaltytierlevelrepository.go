package repository


type LoyaltyTierLevel struct {
	Id int `gorm:"primary_key;column:id"`

	ProfileId int `gorm:"column:profile_id"`

	TierLevel int `gorm:"column:tier_level"`

	Name string `gorm:"column:name"`
	DisplayName string `gorm:"column:display_name"`

	BookingsPerYear int `gorm:"column:bookings_per_year"`
}


func (m *LoyaltyTierLevel) TableName() string {
	return "loyalty_tier_level"
}

type ILoyaltyTierLevelRepository interface {
	List() []*LoyaltyTierLevel
}

type LoyaltyTierLevelRepository struct {
	BaseRepository
}

func NewLoyaltyTierLevelRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltyTierLevelRepository {

	rep := &LoyaltyTierLevelRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *LoyaltyTierLevelRepository) List() []*LoyaltyTierLevel {

	ormDb := m.GetConnection()

	var loyaltyTierLevels []*LoyaltyTierLevel

	ormDb.Find(&loyaltyTierLevels)

	return loyaltyTierLevels
}
