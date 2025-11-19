package repository

import "encoding/json"

type RapidPropertyContent struct {
	Id              int64           `json:"id" gorm:"column:id"`
	Name            string          `json:"name" gorm:"column:name"`
	Phone           string          `json:"phone" gorm:"column:phone"`
	Fax             string          `json:"fax" gorm:"column:fax"`
	Rank            string          `json:"rank" gorm:"column:rank"`
	MultiUnit       bool            `json:"multi_unit" gorm:"column:multi_unit"`
	Address         json.RawMessage `json:"address" gorm:"column:address"`
	Ratings         json.RawMessage `json:"ratings" gorm:"column:ratings"`
	Location        json.RawMessage `json:"location" gorm:"column:location"`
	BusinessModel   json.RawMessage `json:"business_model" gorm:"column:business_model"`
	CheckIn         json.RawMessage `json:"checkin" gorm:"column:checkin"`
	CheckOut        json.RawMessage `json:"checkout" gorm:"column:checkout"`
	Fees            json.RawMessage `json:"fees" gorm:"column:fees"`
	OnSitePayments  json.RawMessage `json:"onsite_payments" gorm:"column:onsite_payments"`
	Rooms           json.RawMessage `json:"rooms" gorm:"column:rooms"`
	Rates           json.RawMessage `json:"rates" gorm:"column:rates"`
	Dates           json.RawMessage `json:"dates" gorm:"column:dates"`
	Descriptions    json.RawMessage `json:"descriptions" gorm:"column:descriptions"`
	Airports        json.RawMessage `json:"airports" gorm:"column:airports"`
	Themes          json.RawMessage `json:"themes" gorm:"column:themes"`
	Statistics      json.RawMessage `json:"statistics" gorm:"column:statistics"`
	Chain           json.RawMessage `json:"chain" gorm:"column:chain"`
	Brand           json.RawMessage `json:"brand" gorm:"column:brand"`
	SpokenLanguages json.RawMessage `json:"spoken_languages" gorm:"column:spoken_languages"`
}

func (m *RapidPropertyContent) TableName() string {
	return "r_property"
}

type IRapidPropertyContentRepository interface {
	Save(data *RapidPropertyContent) error
	Get(hotelId int64) *RapidPropertyContent
}

type RapidPropertyContentRepository struct {
	BaseRepository
}

func NewRapidPropertyContentRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RapidPropertyContentRepository {

	rep := &RapidPropertyContentRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RapidPropertyContentRepository) Save(data *RapidPropertyContent) error {

	ormDb := m.GetConnection()
	var temp RapidPropertyContent
	return ormDb.Where(&RapidPropertyContent{
		Id: data.Id,
	}).Assign(data).FirstOrCreate(&temp).Error
}

func (m *RapidPropertyContentRepository) Get(hotelId int64) *RapidPropertyContent {
	ormDb := m.GetConnection()

	var result RapidPropertyContent

	if ormDb.Where("id=?", hotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}
