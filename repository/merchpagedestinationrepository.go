package repository

import (
	"encoding/json"
	"fmt"
	"time"
)

type MerchpageDestination struct {
	Id                     int                         `gorm:"primary_key;column:id" json:"id"`
	DestinationCountryCode string                      `gorm:"column:destination_country_code"`
	DestinationKeyword     string                      `gorm:"column:destination_keyword"`
	MerchpageId            int                         `gorm:"column:merchpage_id"`
	DestinationDetailsText string                      `gorm:"column:destination_details"`
	DestinationDetails     *MerchpageDestinationDetail `gorm:"-"`
	CreatedAt              time.Time                   `gorm:"column:created_at"`
}

type MerchpageDestinationDetail struct {
	Destination *MerchpageDestinationSection `json:"destination"`
}

type MerchpageDestinationSection struct {
	DisplayName  string                    `json:"displayName"`
	HeaderImage  string                    `json:"headerImage"`
	FooterImage  string                    `json:"footerImage"`
	Currency     string                    `json:"currency"`
	SectionOne   MerchpageSectionWithItems `json:"sectionOne"`
	SectionTwo   MerchpageSectionWithItems `json:"sectionTwo"`
	SectionThree MerchpageSectionWithItems `json:"sectionThree"`
	SectionFour  MerchpageSectionWithItems `json:"sectionFour"`
	SectionFive  MerchpageSectionWithItems `json:"sectionFive"`
}

type MerchpageSectionItem struct {
	Header string `json:"header"`
	Body   string `json:"body"`
}

type MerchpageSectionWithItems struct {
	Header string                 `json:"header"`
	Body   string                 `json:"body"`
	Items  []MerchpageSectionItem `json:"items"`
}

func (m *MerchpageDestination) TableName() string {
	return "merchpage_destination"
}

type IMerchpageDestinationRepository interface {
	Get(id int) *MerchpageDestination
	GetByMerchPageId(id int) *MerchpageDestination
	GetByKeyword(keyword string) *MerchpageDestination
	Save(data *MerchpageDestination) *MerchpageDestination
}

type MerchpageDestinationRepository struct {
	BaseRepository
}

func NewMerchpageDestinationRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *MerchpageDestinationRepository {

	rep := &MerchpageDestinationRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *MerchpageDestinationRepository) Save(data *MerchpageDestination) *MerchpageDestination {

	ormDb := m.GetConnection()

	if data.Id == 0 {

		ormDb.Create(data)
	} else {

		ormDb.Save(data)
	}

	return data
}

func (m *MerchpageDestinationRepository) Get(id int) *MerchpageDestination {

	ormDb := m.GetConnection()

	var ret *MerchpageDestination = &MerchpageDestination{}

	notFound := ormDb.Where(id).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		if ret.DestinationDetailsText != "" {
			err := json.Unmarshal([]byte(ret.DestinationDetailsText), &ret.DestinationDetails)
			if err != nil {
				fmt.Println("Error on unmarshal", ret.DestinationDetailsText, err)
			}
		}
		return ret
	}
}

func (m *MerchpageDestinationRepository) GetByMerchPageId(id int) *MerchpageDestination {

	ormDb := m.GetConnection()

	var ret *MerchpageDestination = &MerchpageDestination{}

	notFound := ormDb.Where("merchpage_id=?", id).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		if ret.DestinationDetailsText != "" {
			ret.DestinationDetails = &MerchpageDestinationDetail{}
			err := json.Unmarshal([]byte(ret.DestinationDetailsText), &ret.DestinationDetails)
			if err != nil {
				fmt.Println("Error on unmarshal", ret.DestinationDetailsText, err)
			}
		}
		return ret
	}
}

func (m *MerchpageDestinationRepository) GetByKeyword(keyword string) *MerchpageDestination {

	ormDb := m.GetConnection()

	var ret *MerchpageDestination = &MerchpageDestination{}

	notFound := ormDb.Where("destination_keyword=?", keyword).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		if ret.DestinationDetailsText != "" {
			err := json.Unmarshal([]byte(ret.DestinationDetailsText), &ret.DestinationDetails)
			if err != nil {
				fmt.Println("Error on unmarshal", ret.DestinationDetailsText, err)
			}
		}
		return ret
	}
}
