package repository

import (
	"database/sql"
	"time"
)

type LoyaltyPromotionUsage struct {
	Id                   int           `gorm:"primary_key;column:id"`
	UserId               int           `gorm:"column:user_id"`
	LoyaltyPromotionId   sql.NullInt64 `gorm:"loyalty_promotion_id"`
	LoyaltyPromotionName string        `gorm:"loyalty_promotion_name"`
	GrantedNum           int           `gorm:"granted_num"`
	CreatedAt            time.Time     `gorm:"column:created_at"`
}

func (m *LoyaltyPromotionUsage) TableName() string {
	return "loyalty_promotion_usage"
}

type ILoyaltyPromotionUsageRepository interface {
	FindPromoUsage(UserId int, PromoId string) []*LoyaltyPromotionUsage
	FindLatestPromoUsage(UserId int) *LoyaltyPromotionUsage
	SavePromotionUsage(promo *LoyaltyPromotionUsage) interface{}
}

type LoyaltyPromotionUsageRepository struct {
	BaseRepository
}

func NewLoyaltyPromotionUsageRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltyPromotionUsageRepository {
	rep := &LoyaltyPromotionUsageRepository{}
	rep.RepositoryConnectionSettings = repositoryConnectionSettings
	return rep
}
func (m *LoyaltyPromotionUsageRepository) FindPromoUsage(UserId int, PromoName string) []*LoyaltyPromotionUsage {
	ormDb := m.GetConnection()

	var promotionUsages []*LoyaltyPromotionUsage

	ormDb.Where(`user_id = ? and loyalty_promotion_name = ?`, UserId, PromoName).Find(&promotionUsages)

	return promotionUsages
}

func (m LoyaltyPromotionUsageRepository) FindLatestPromoUsage(UserId int) *LoyaltyPromotionUsage {

	ormDb := m.GetConnection()
	var promotionUsage LoyaltyPromotionUsage

	result := ormDb.Where("user_id = ?", UserId).Order("created_at DESC").First(&promotionUsage)
	if result.Error != nil {
		return nil
	}

	return &promotionUsage
}

func (m *LoyaltyPromotionUsageRepository) SavePromotionUsage(promo *LoyaltyPromotionUsage) interface{} {
	ormDb := m.GetConnection()

	if promo.Id == 0 {
		return ormDb.Create(promo).Value
	} else {
		return ormDb.Save(promo).Value
	}
}
