package integration

import (
	"encoding/json"

	"roomres/hoteldataimport/restel"
)

func ConvertRestelImages(images []string) (string, error) {
	commonImages := &Images{
		Images: []*Image{},
	}

	for idx, image := range images {
		isPrimary := false
		if idx == 0 {
			isPrimary = true
		}

		commonImages.Images = append(commonImages.Images, &Image{
			Primary:      isPrimary,
			Name:         "",
			Url:          image,
			ThumbnailUrl: image,
		})
	}

	ret, err := json.Marshal(commonImages)
	return string(ret), err
}

func ConvertRestelDescriptions(description string) (string, error) {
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

func ConvertRestelFacilities(
	facilities []*restel.Facility,
) (string, error) {
	commonFacilities := &Facilities{
		Facilities: []*Facility{},
	}

	for _, item := range facilities {
		commonFacilities.Facilities = append(commonFacilities.Facilities, &Facility{
			Name:     item.Desc,
			Category: item.Code,
			Url:      "",
		})
	}

	ret, err := json.Marshal(commonFacilities)
	return string(ret), err
}

func ConvertRestelDestinations(hotel *restel.Hotel) (string, error) {
	commonDestination := &Destinations{
		Destinations: []*Destination{},
	}

	commonDestination.Destinations = append(commonDestination.Destinations, &Destination{
		Address1:   hotel.HotelAddress,
		Address2:   "",
		City:       hotel.HotelTown, //hotel.City["content"],
		State:      hotel.HotelProvince,
		Country:    hotel.Country,
		PostalCode: hotel.ZipCode,
	})

	ret, err := json.Marshal(commonDestination)
	return string(ret), err
}

func ConvertRestelRooms(rooms []*restel.RoomType) (string, error) {
	commonRooms := &Rooms{
		Rooms: []*Room{},
	}

	for _, item := range rooms {
		commonRooms.Rooms = append(commonRooms.Rooms, &Room{
			Name:        item.NameEn,
			TypeName:    item.Code, //roomType.TypeDescription["content"],
			Description: item.DescEn,
			BedType:     "", //roomType.CharacteristicDescription["content"],
			Pictures:    nil,
			MaxChildren: ConvertStringToInt(item.Children),
			MaxAdults:   ConvertStringToInt(item.Adults),
			MinChildren: 0,
			MinAdults:   0,
			MaxExtraBed: 0,
			MaxInfant:   0,
			MaxPax:      ConvertStringToInt(item.Adults),
			MinPax:      0,
			NumOfRoom:   0,
		})
	}

	ret, err := json.Marshal(commonRooms)
	return string(ret), err
}

func ConvertRestelGeneral(hotel *restel.Hotel) (string, error) {

	commonGeneral := &General{
		Name:       hotel.Name,
		StarRating: hotel.Category,
		NumOfRooms: ConvertStringToInt(hotel.NumOfRooms),
		Url:        hotel.Web,
		Emails:     []string{hotel.Mail},
		Phones:     []string{hotel.Phone},
		Latitude:   ConvertStringToFloat32(hotel.Latitude),
		Longitude:  ConvertStringToFloat32(hotel.Longitude),
		Remark:     "",
		ChildPolicy: &ChildPolicy{
			ChildrenAgeFrom: ConvertStringToInt(hotel.MinChildrenAge),
			ChildrenAgeTo:   ConvertStringToInt(hotel.MaxChildrenAge),
		},
		CheckIn:  hotel.CheckIn,
		CheckOut: hotel.CheckOut,
		Currency: hotel.Currency,
	}

	if hotel.LogoImage != "" {
		commonGeneral.Image = hotel.LogoImage
	} else if len(hotel.Images) > 0 {
		commonGeneral.Image = hotel.Images[0]
	}

	ret, err := json.Marshal(commonGeneral)
	return string(ret), err
}
