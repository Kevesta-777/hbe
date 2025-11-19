package repository

import (
	"time"
)

type LoyaltyTierPromo struct {
	Id            int       `gorm:"primary_key;column:id"`
	UserId        int       `gorm:"column:user_id"`
	PromoTierId   int       `gorm:"column:promo_tier_id"`
	PromoFromDate time.Time `gorm:"column:promo_from_date"`
	PromoToDate   time.Time `gorm:"column:promo_to_date"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (m *LoyaltyTierPromo) TableName() string {
	return "user_loyalty_tier_promo"
}

type ILoyaltyTierPromoRepository interface {
	GetPromoTier(userId int64) *LoyaltyTierPromo
}

type LoyaltyTierPromoRepository struct {
	BaseRepository
}

func NewLoyaltyTierPromoRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltyTierPromoRepository {

	rep := &LoyaltyTierPromoRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *LoyaltyTierPromoRepository) GetPromoTier(userId int64) *LoyaltyTierPromo {

	ormDb := m.GetConnection()

	var ret *LoyaltyTierPromo = &LoyaltyTierPromo{}

	notFound := ormDb.Where(`user_id = ?`, userId).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}
