package repository

import (
	"encoding/json"
	"time"
)

const (
	DashboardReportType_AgodaMismatch     int = 1
	DashboardReportType_DeferBookings     int = 2
	DashboardReportType_GetARoomMismatch  int = 3
	DashboardReportType_DidaMismatch      int = 4
	DashboardReportType_GetDRoomMismatch  int = 5
	DashboardReportType_HotelbedsMismatch int = 6
	DashboardReportType_DotwMismatch      int = 7
	DashboardReportType_WebbedsMismatch   int = 8
	DashboardReportType_DotwPromoMismatch int = 9
)

type DashboardReport struct {
	Id             int                  `gorm:"primary_key;column:id"`
	ReportTypeId   int                  `gorm:"column:report_type_id"`
	ReportDataJson string               `gorm:"column:report_data" json:"-"`
	ReportData     *DashboardReportData `gorm:"-"`
	ReportName     string               `gorm:"column:report_name"`
	CreatedAt      time.Time            `gorm:"column:created_at"`
	UpdatedAt      time.Time            `gorm:"column:updated_at"`
}

type DashboardReportData struct {
	ReportTypeId int                      `gorm:"column:report_type_id" json:"report_type_id"`
	Cols         []*DashboardReportColumn `gorm:"column:cols" json:"cols"`
	Rows         []*DashboardReportRow    `gorm:"column:rows" json:"rows"`
}

type DashboardReportColumn struct {
	DisplayName string `gorm:"column:display_name" json:"display_name"`
}

type DashboardReportRow struct {
	Values []string `gorm:"column:v" json:"v"`
}

func (m *DashboardReport) TableName() string {
	return "dashboardreport"
}

func (m *DashboardReport) Encode() {
	bytes, err := json.Marshal(m.ReportData)
	if err == nil {
		m.ReportDataJson = string(bytes)
	}
}

func (m *DashboardReport) Decode() {
	json.Unmarshal([]byte(m.ReportDataJson), &m.ReportData)
}

type IDashboardReportRepository interface {
	ListAll() []*DashboardReport
	GetByType(typeId int) (*DashboardReport, bool)
	Save(data *DashboardReport) *DashboardReport
}

type DashboardReportRepository struct {
	BaseRepository
}

func NewDashboardReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *DashboardReportRepository {

	rep := &DashboardReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *DashboardReportRepository) ListAll() []*DashboardReport {

	ormDb := m.GetConnection()

	var results []*DashboardReport

	ormDb.Find(&results)

	for _, item := range results {
		item.Decode()
	}

	return results
}

func (m *DashboardReportRepository) GetByType(typeId int) (*DashboardReport, bool) {

	ormDb := m.GetConnection()

	var result *DashboardReport = &DashboardReport{}

	query := ormDb.Where(`"report_type_id"=?`, typeId).First(result)
	if query.RecordNotFound() {
		return nil, true
	} else if query.Error != nil {
		return nil, false
	}

	result.Decode()
	return result, true
}

func (m *DashboardReportRepository) Save(data *DashboardReport) *DashboardReport {

	ormDb := m.GetConnection()

	data.Encode()

	old, _ := m.GetByType(data.ReportTypeId)
	data.UpdatedAt = time.Now()

	if old == nil {
		data.CreatedAt = time.Now()
		ormDb.Create(data)
	} else {
		data.Id = old.Id
		ormDb.Save(data)
	}

	return data
}
