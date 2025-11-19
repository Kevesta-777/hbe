package hotelcollection

import (
	"encoding/json"
	"roomres/repository"
	"roomres/utils"
)

type HotelCollectionDb struct {
	HotelCollection *repository.HotelCollection

	FacilityInfo *FacilityInfo
	SearchInfo   *SearchInfo
	BasicInfo    *BasicInfo
}

func (m *HotelCollectionDb) Serialize() {

	if m.HotelCollection == nil {
		return
	}

	m.HotelCollection.FacilityInfoJson = utils.EmptyJson
	if m.FacilityInfo != nil {
		data, err := json.Marshal(m.FacilityInfo)
		if err == nil {
			m.HotelCollection.FacilityInfoJson = string(data)
		}
	}

	m.HotelCollection.BasicInfoJson = utils.EmptyJson
	if m.BasicInfo != nil {
		data, err := json.Marshal(m.BasicInfo)
		if err == nil {
			m.HotelCollection.BasicInfoJson = string(data)
		}
	}

	m.HotelCollection.SearchInfoJson = utils.EmptyJson
	if m.SearchInfo != nil {
		data, err := json.Marshal(m.SearchInfo)
		if err == nil {
			m.HotelCollection.SearchInfoJson = string(data)
		}
	}
}

func NewHotelCollectionDb(hotelCollection *repository.HotelCollection) (*HotelCollectionDb, error) {

	if hotelCollection.FacilityInfoJson == "" ||
		hotelCollection.SearchInfoJson == "" ||
		hotelCollection.BasicInfoJson == "" {

		return &HotelCollectionDb{
			HotelCollection: hotelCollection,
			SearchInfo:      nil,
			FacilityInfo:    nil,
			BasicInfo:       nil,
		}, nil
	}

	facilityInfo, err := NewFacilityInfoFromJson(hotelCollection.FacilityInfoJson)

	if err != nil {
		return &HotelCollectionDb{
			HotelCollection: hotelCollection,
			SearchInfo:      nil,
			BasicInfo:       nil,
			FacilityInfo:    facilityInfo,
		}, err
	}

	basicInfo, err := NewBasicInfoFromJson(hotelCollection.FacilityInfoJson)

	if err != nil {
		return &HotelCollectionDb{
			HotelCollection: hotelCollection,
			SearchInfo:      nil,
			FacilityInfo:    facilityInfo,
			BasicInfo:       basicInfo,
		}, err
	}

	searchInfo, err := NewSearchInfoFromJson(hotelCollection.SearchInfoJson)

	return &HotelCollectionDb{
		HotelCollection: hotelCollection,
		SearchInfo:      searchInfo,
		FacilityInfo:    facilityInfo,
		BasicInfo:       basicInfo,
	}, err
}

func NewFacilityInfoFromJson(data string) (*FacilityInfo, error) {

	var facilityInfo *FacilityInfo

	err := json.Unmarshal([]byte(data), &facilityInfo)

	return facilityInfo, err

}

func NewSearchInfoFromJson(data string) (*SearchInfo, error) {

	var searchInfo *SearchInfo

	err := json.Unmarshal([]byte(data), &searchInfo)

	return searchInfo, err

}

func NewBasicInfoFromJson(data string) (*BasicInfo, error) {

	var basicInfo *BasicInfo

	err := json.Unmarshal([]byte(data), &basicInfo)

	return basicInfo, err

}
