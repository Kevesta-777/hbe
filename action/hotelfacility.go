package action

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"roomres/model/rapid"
	"roomres/repository"
	"roomres/rrcontext"
)

type HotelFacilityAction struct {
	Context *rrcontext.Context

	HotelFacilityRepository repository.IHotelFacilityRepository
	HotelCategoryRepository repository.IHotelCategoryRepository
}

func NewHotelFacilityAction(context *rrcontext.Context) *HotelFacilityAction {
	return &HotelFacilityAction{
		Context: context,

		HotelFacilityRepository: context.RepositoryFactory.CreateHotelFacilityRepository(),
		HotelCategoryRepository: context.RepositoryFactory.CreateHotelCategoryRepository(),
	}
}

func (m *HotelFacilityAction) ImportDictionaryFromFile(fileName string) {

	f, err := os.Open(fileName)

	if err != nil {
		log.Fatal(err)
	}

	err = m.ImportDictionaryFromReader(f)

	if err != nil {
		log.Fatal(err)
	}
}

func (m *HotelFacilityAction) ImportDictionaryFromReader(r io.Reader) error {

	d := json.NewDecoder(r)

	var dictionary *rapid.Dictionary

	err := d.Decode(&dictionary)

	if err != nil {
		fmt.Println("ImportDictionaryFromReader", err)

		return err
	}

	m.ImportDictionary(dictionary)

	return nil
}

func (m *HotelFacilityAction) ImportDictionary(dictionary *rapid.Dictionary) {

	if dictionary == nil {
		return
	}

	m.ImportHotelFacilities(dictionary.PropertyAmenities, "")
	m.ImportHotelFacilities(dictionary.RoomAmenities, "r-")
	m.ImportHotelCategories(dictionary.Categories)
}

func (m *HotelFacilityAction) ImportHotelFacilities(items map[string]*rapid.AmenityDictionaryItem, codePrefix string) {

	if items == nil {
		return
	}

	for _, item := range items {

		code := fmt.Sprintf("%s%s", codePrefix, item.Id)

		var hotelFacility = m.HotelFacilityRepository.GetByCode(code)

		if hotelFacility == nil {

			hotelFacility = &repository.HotelFacility{
				Id:       0,
				Code:     code,
			}
		}

		hotelFacility.Name = item.Name
		hotelFacility.HasValue = item.HasValue

		//fmt.Println(item , hotelFacility)

		m.HotelFacilityRepository.Save(hotelFacility)
	}
}

func(m *HotelFacilityAction) ImportHotelCategories(items map[string]*rapid.Category) {

	if items == nil {
		return
	}

	for _, item := range items {

		code := item.Id

		var hotelCategory = m.HotelCategoryRepository.GetByCode(code)

		if hotelCategory == nil {

			hotelCategory = &repository.HotelCategory{
				Id:       0,
				Code:     code,
			}
		}

		hotelCategory.Name = item.Name

		//fmt.Println(item , hotelFacility)

		m.HotelCategoryRepository.Save(hotelCategory)
	}
}