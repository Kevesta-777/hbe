package repository

import (
	"database/sql"
	"fmt"
)

type Provider struct {
	Id                  int            `gorm:"column:id"`
	Name                string         `gorm:"column:name"`
	Status              int            `gorm:"column:status"`
	UsStatus            int            `gorm:"column:us_status"`
	NzStatus            int            `gorm:"column:nz_status"`
	InStatus            int            `gorm:"column:in_status"`
	HotelCodeTemplate   string         `gorm:"column:hotel_code_template"`
	MappingProviderName sql.NullString `gorm:"column:mapping_provider_name"`

	AuGst int `gorm:"column:au_gst"`
}

func (m *Provider) TableName() string {
	return "providers"
}

// MARKET SPECIFIC LOGIC
func (m *Provider) GetStatus(profileId int) int {

	if profileId == 1 {
		return m.Status
	} else if profileId == 2 {
		return m.UsStatus
	} else if profileId == 3 {
		return m.NzStatus
	} else if profileId == 4 {
		return m.InStatus
	} else {
		return 0
	}
}

func (m *Provider) IsEnabled(profileId int) bool {

	return m.GetStatus(profileId) == 1
}

func (m *Provider) IsAuGst() bool {
	return m.AuGst == 1
}

type IProviderRepository interface {
	Get(id int) *Provider
	ListProviders() []*Provider
	List() []*Provider
	Map() map[int]*Provider
	UpdateProviderStatus(providerId int, code string, enableStatus int) bool
}

type ProviderRepository struct {
	BaseRepository
}

func NewProviderRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProviderRepository {

	rep := &ProviderRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProviderRepository) Get(id int) *Provider {

	ormDb := m.GetConnection()

	var provider Provider

	if ormDb.First(&provider, id).RecordNotFound() {
		return nil
	} else {
		return &provider
	}
}

func (m *ProviderRepository) UpdateProviderStatus(providerId int, code string, enableStatus int) bool {

	ormDb := m.GetConnection()
	provider := &Provider{}
	notFound := ormDb.Where(providerId).First(provider).RecordNotFound()
	if notFound == false {

		if code == "AU" {
			provider.Status = enableStatus
		}
		if code == "US" {
			provider.UsStatus = enableStatus
		}
		if code == "IN" {
			provider.InStatus = enableStatus
		}
		if code == "NZ" {
			provider.NzStatus = enableStatus
		}
		fmt.Println("AU status xx:", provider.Status)
		fmt.Println("providerId  xx:", providerId)
		fmt.Println("enableStatus  xx:", enableStatus)
		// provider. = targetStatus
		ormDb.Save(provider)

		return true
	}

	return false
}

func (m *ProviderRepository) ListProviders() []*Provider {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var providers []*Provider

	ormDb.Find(&providers)

	return providers
}

func (m *ProviderRepository) List() []*Provider {
	return m.ListProviders()
}

func (m *ProviderRepository) Map() map[int]*Provider {

	items := map[int]*Provider{}

	for _, provider := range m.List() {
		items[provider.Id] = provider
	}

	return items
}
