package repository

import "database/sql"

type ZohoPromoView struct {
	Id        int          `gorm:"primary_key;column:id"`
	ViewId    string       `gorm:"column:view_id"`
	PromoType int          `gorm:"column:promo_type"`
	DeletedAt sql.NullTime `gorm:"column:deleted_at"`
}

func (m *ZohoPromoView) TableName() string {
	return "zoho_promo_views"
}

const (
	ZohoPromoRateMultiplier int = 1
	ZohoPromoFixedAmount    int = 2
)

type ZohoPromoViewRepository struct {
	BaseRepository
}

type IZohoPromoViewRepository interface {
	GetAllViews() []*ZohoPromoView
}

func (m *ZohoPromoViewRepository) GetAllViews() []*ZohoPromoView {
	ormDb := m.GetConnection()

	var views []*ZohoPromoView
	ormDb.Find(&views, "deleted_at IS NULL")
	return views
}

func NewZohoPromoViewRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ZohoPromoViewRepository {

	rep := &ZohoPromoViewRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}
