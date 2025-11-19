package repository

import (
	"database/sql"
	"time"
)

type BdSupplierHotelPerformance struct {
	Id            int             `gorm:"primary_key;column:id"`
	ProfileId     int             `gorm:"column:profile_id"`
	ProviderId    int             `gorm:"column:provider_id"`
	DateId        int             `gorm:"column:date_id"`
	HotelId       int             `gorm:"column:hotel_id"`
	CounterSearch int             `gorm:"column:counter_search"`
	MinRate       sql.NullFloat64 `gorm:"column:min_rate"`
	UpdatedAt     time.Time       `gorm:"column:updated_at"`
}

func (m *BdSupplierHotelPerformance) TableName() string {
	return "bd_supplierhotel_performance"
}

type IBdSupplierHotelPerformanceRepository interface {
	Create(item *BdSupplierHotelPerformance) error
	Update(item *BdSupplierHotelPerformance) error
}

type BdBdSupplierHotelPerformanceRepository struct {
	BaseRepository
}

func NewBdSupplierHotelPerformanceRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BdBdSupplierHotelPerformanceRepository {

	rep := &BdBdSupplierHotelPerformanceRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BdBdSupplierHotelPerformanceRepository) Create(item *BdSupplierHotelPerformance) error {

	ormDb := m.GetConnection()

	return ormDb.Create(item).Error
}

func (m *BdBdSupplierHotelPerformanceRepository) Update(item *BdSupplierHotelPerformance) error {

	ormDb := m.GetConnection()

	return ormDb.Save(item).Error
}
