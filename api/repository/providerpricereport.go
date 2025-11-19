package repository

import (
	"github.com/jinzhu/gorm"
	. "roomres/api/model"
)

type ProviderPriceReportRepository struct {
	BaseRepository
}

func NewProviderPriceReportRepository(db *gorm.DB) *ProviderPriceReportRepository {
	rep := &ProviderPriceReportRepository{}
	rep.Db = db
	return rep
}

func (m *ProviderPriceReportRepository) GetProviderPrices(hotelId int) (providerPriceReports []*ProviderPriceReport, err error) {
	db := m.GetConnection()
	err = db.Where("hotel_id = ?", hotelId).Find(&providerPriceReports).Error
	return
}
