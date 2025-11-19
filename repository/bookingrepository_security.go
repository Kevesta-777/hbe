package repository

import (
	"encoding/json"
	"fmt"
)

type BookingSecurity struct {
	BookingId int `gorm:"primary_key;column:id"`
	AgencyId  int `gorm:"column:agency_id"`
	UserId    int `gorm:"column:user_id"`
}

func (m *BookingSecurity) TableName() string {
	return "bookings"
}

type ItinerarySecurity struct {
	Id int `gorm:"column:id"`

	UserId   int `gorm:"column:user_id"`
	AgencyId int `gorm:"column:agency_id"`

	Status               int    `gorm:"column:status"`
	TemplateAccessType   int    `gorm:"column:template_access_type"`
	TemplateAccessDetail string `gorm:"column:template_access_details"`
}

type TemplateAccessDetail struct {
	Profiles          []int `json:"profiles"`
	IncludedAgencies  []int `json:"includedAgencies"`
	ExcludedAgencies  []int `json:"excludedAgencies"`
	ShareDefaultQuote int   `json:"shareDefaultQuote"`
}

func (m *ItinerarySecurity) Allow(agencyId int, userId int, profileId int) bool {
	fmt.Println("Called Allow", agencyId, userId, profileId, m.AgencyId, m.TemplateAccessType, m.TemplateAccessDetail)
	if agencyId == m.AgencyId {
		return true
	}

	if m.Status == ItineraryStatusTemplate && m.TemplateAccessType != 0 {
		if m.TemplateAccessDetail == "" {
			return false
		}

		templateAccessDetail := &TemplateAccessDetail{}
		json.Unmarshal([]byte(m.TemplateAccessDetail), templateAccessDetail)

		result := false
		if len(templateAccessDetail.Profiles) > 0 {
			for _, profile := range templateAccessDetail.Profiles {
				if profile == profileId {
					result = true
					break
				}
			}

			if !result {
				return false
			}
		}

		if m.TemplateAccessType == 1 {
			return true
		}

		if m.TemplateAccessType == 2 {
			for _, agency := range templateAccessDetail.IncludedAgencies {
				if agency == agencyId {
					return true
				}
			}

			return false
		}

		if m.TemplateAccessType == 3 {
			for _, agency := range templateAccessDetail.ExcludedAgencies {
				if agency == agencyId {
					return false
				}
			}

			return true
		}

	}

	return false
}

func (m *ItinerarySecurity) TableName() string {
	return "itinerary"
}

func (m *BookingItineraryRepository) GetSecurity(id int) *ItinerarySecurity {

	ormDb := m.GetConnection()

	var itinerarySecurity = &ItinerarySecurity{}

	notFound := ormDb.Where(id).First(itinerarySecurity).RecordNotFound()

	if notFound {
		return nil
	} else {
		return itinerarySecurity
	}
}

func (m *BookingRepository) GetSecurity(bookingId int) *BookingSecurity {

	ormDb := m.GetConnection()

	var bookingSecurity = &BookingSecurity{}
	notFound := ormDb.Where(bookingId).First(bookingSecurity).RecordNotFound()
	if notFound {
		return nil
	} else {
		return bookingSecurity
	}
}
