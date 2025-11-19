package integration

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"roomres/hoteldataimport/hb"
)

func ConvertHBImages(images []*hb.Image, imageTypeMap map[string]*hb.ImageType) (string, error) {
	commonImages := &Images{
		Images: []*Image{},
	}

	for _, image := range images {
		isPrimary := false
		if image.Order == 1 {
			isPrimary = true
		}

		imageType := imageTypeMap[image.ImageTypeCode]

		commonImages.Images = append(commonImages.Images, &Image{
			Primary:      isPrimary,
			Name:         imageType.Description["content"],
			Url:          "http://photos.hotelbeds.com/giata/bigger/" + image.Path,
			ThumbnailUrl: "http://photos.hotelbeds.com/giata/" + image.Path,
		})
	}

	ret, err := json.Marshal(commonImages)
	return string(ret), err
}

func ConvertHBDescriptions(description string) (string, error) {
	commonDescriptions := &Descriptions{
		Descriptions: []*Description{},
	}

	commonDescriptions.Descriptions = append(commonDescriptions.Descriptions, &Description{
		Type: "primary",
		Body: description,
	})

	ret, err := json.Marshal(commonDescriptions)
	return string(ret), err
}

func ConvertHBFacilities(
	facilities []*hb.Facility,
	facilityTypeMap map[int]*hb.FacilityType,
	facilityGroupMap map[int]*hb.FacilityGroup,
) (string, error) {
	commonFacilities := &Facilities{
		Facilities: []*Facility{},
	}

	for _, item := range facilities {
		commonFacilities.Facilities = append(commonFacilities.Facilities, &Facility{
			Name:     facilityTypeMap[item.FacilityCode].Description["content"],
			Category: facilityGroupMap[item.FacilityGroupCode].Description["content"],
		})
	}

	ret, err := json.Marshal(commonFacilities)
	return string(ret), err
}

func ConvertHBDestinations(hotel *hb.Hotel, countryMap map[string]*hb.Country) (string, error) {
	commonDestination := &Destinations{
		Destinations: []*Destination{},
	}

	if _, ok := countryMap[hotel.CountryCode]; !ok {
		return "", errors.New(fmt.Sprint("Country %s not found", hotel.CountryCode))
	}


	commonDestination.Destinations = append(commonDestination.Destinations, &Destination{
		Address1:   hotel.Address["content"],
		Address2:   "",
		City:       hotel.City["content"],
		State:      "",
		Country:    countryMap[hotel.CountryCode].Description["content"],
		PostalCode: hotel.PostalCode,
	})

	ret, err := json.Marshal(commonDestination)
	return string(ret), err
}

func ConvertHBRooms(rooms []*hb.Room, roomTypeMap map[string]*hb.RoomType) (string, error) {
	commonRooms := &Rooms{
		Rooms: []*Room{},
	}

	for _, item := range rooms {
		roomType := roomTypeMap[item.RoomTypeCode]
		if roomType != nil {
			commonRooms.Rooms = append(commonRooms.Rooms, &Room{
				Name:        roomType.Description,
				Code:        roomType.Code,
				TypeName:    "", //roomType.TypeDescription["content"],
				Description: roomType.Description,
				BedType:     "", //roomType.CharacteristicDescription["content"],
				Pictures:    nil,
				MaxChildren: roomType.MaxChildren,
				MaxAdults:   roomType.MaxAdults,
				MinChildren: roomType.MinChildren,
				MinAdults:   roomType.MinAdults,
				MaxExtraBed: 0,
				MaxInfant:   0,
				MaxPax:      roomType.MaxPax,
				MinPax:      roomType.MinPax,
				NumOfRoom:   0,
			})
		}
	}

	ret, err := json.Marshal(commonRooms)
	return string(ret), err
}

func ConvertHBGeneral(hotel *hb.Hotel, categoryMap map[string]*hb.Category) (string, error) {
	var phones []string
	for _, phone := range hotel.Phones {
		phones = append(phones, phone.PhoneNumber)
	}
	commonGeneral := &General{
		Name:        hotel.Name["content"],
		StarRating:  GetHBStarRating(hotel, categoryMap), //ConvertIntToString(categoryMap[hotel.CategoryCode].SimpleCode),
		NumOfRooms:  0,
		Url:         hotel.Web,
		Emails:      []string{hotel.Email},
		Phones:      phones,
		Latitude:    hotel.Coordinates["latitude"],
		Longitude:   hotel.Coordinates["longitude"],
		Remark:      "",
		ChildPolicy: nil,
	}

	ret, err := json.Marshal(commonGeneral)
	return string(ret), err
}

func GetHBStarRating(hotel *hb.Hotel, categoryMap map[string]*hb.Category) string {

	category, ok := categoryMap[hotel.CategoryCode]

	if ok {
		return strconv.Itoa(category.SimpleCode)
	}

	ratingStr := strings.Replace(hotel.S2C, "*", "", -1)

	rating, err := strconv.Atoi(ratingStr)

	if err == nil {

		if strings.Index(hotel.S2C, "*") >= 0 {
			rating++
		}

		return strconv.Itoa(rating)
	}

	return ""
}
