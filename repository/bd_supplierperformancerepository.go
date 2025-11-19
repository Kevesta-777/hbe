package repository

import "time"

type BdSupplierPerformance struct {
	Id        int `gorm:"primary_key;column:id"`
	ProfileId int `gorm:"column:profile_id"`
	/*UserId                 int       `gorm:"column:user_id"`
	AgencyId               int       `gorm:"column:agency_id"`*/
	DestinationCountryCode string  `gorm:"column:destination_country_code"`
	DestinationId          int     `gorm:"column:destination_id"`
	DestinationHotelId     int     `gorm:"column:destination_hotel_id"`
	ProviderId             int     `gorm:"column:provider_id"`
	DateId                 int     `gorm:"column:date_id"`
	Searches               int     `gorm:"column:counter_search"`
	Hotels                 int     `gorm:"column:counter_hotel"`
	HotelsOta              int     `gorm:"column:counter_hotel_ota"`
	Leads                  int     `gorm:"column:counter_lead"`
	LowestLeads            int     `gorm:"column:counter_lowest_lead"`
	LowestLeadsOta         int     `gorm:"column:counter_lowest_lead_ota"`
	LeadKpiTotal           float32 `gorm:"column:counter_lead_kpi_total"`
	LeadKpiOtaTotal        float32 `gorm:"column:counter_lead_kpi_ota_total"`

	LeadLossLess1  int `gorm:"column:lead_loss_less_1"`
	LeadLoss1To3   int `gorm:"column:lead_loss_1_to_3"`
	LeadLoss3To5   int `gorm:"column:lead_loss_3_to_5"`
	LeadLoss5To10  int `gorm:"column:lead_loss_5_to_10"`
	LeadLossMore10 int `gorm:"column:lead_loss_more_10"`

	LeadLossOtaLess1  int `gorm:"column:lead_loss_less_1_ota"`
	LeadLossOta1To3   int `gorm:"column:lead_loss_1_to_3_ota"`
	LeadLossOta3To5   int `gorm:"column:lead_loss_3_to_5_ota"`
	LeadLossOta5To10  int `gorm:"column:lead_loss_5_to_10_ota"`
	LeadLossOtaMore10 int `gorm:"column:lead_loss_more_10_ota"`

	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (m *BdSupplierPerformance) TableName() string {
	return "bd_supplier_performance"
}

type IBdSupplierPerformanceRepository interface {
	Create(item *BdSupplierPerformance) error
	Update(item *BdSupplierPerformance) error
}

type BdSupplierPerformanceRepository struct {
	BaseRepository
}

func NewBdSupplierPerformanceRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BdSupplierPerformanceRepository {

	rep := &BdSupplierPerformanceRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BdSupplierPerformanceRepository) Create(item *BdSupplierPerformance) error {

	ormDb := m.GetConnection()

	return ormDb.Create(item).Error
}

func (m *BdSupplierPerformanceRepository) Update(item *BdSupplierPerformance) error {

	ormDb := m.GetConnection()

	return ormDb.Save(item).Error
}
