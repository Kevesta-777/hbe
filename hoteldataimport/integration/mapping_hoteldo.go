package integration

import (
	"encoding/json"
	"strings"

	"roomres/hoteldataimport/hoteldo"
)

func ConvertHotelDoImages(images []*hoteldo.Image) (string, error) {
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
			Name:         image.Description,
			Url:          image.URL,
			ThumbnailUrl: image.URL,
		})
	}

	ret, err := json.Marshal(commonImages)
	return string(ret), err
}

func ConvertHotelDoDescriptions(description string) (string, error) {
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

func ConvertHotelDoFacilities(
	facilities []*hoteldo.Facility,
) (string, error) {
	commonFacilities := &Facilities{
		Facilities: []*Facility{},
	}

	for _, item := range facilities {
		commonFacilities.Facilities = append(commonFacilities.Facilities, &Facility{
			Name:     item.Name,
			Category: item.Id,
			Url:      item.Image,
		})
	}

	ret, err := json.Marshal(commonFacilities)
	return string(ret), err
}

func ConvertHotelDoDestinations(address *hoteldo.Address) (string, error) {
	commonDestination := &Destinations{
		Destinations: []*Destination{},
	}

	commonDestination.Destinations = append(commonDestination.Destinations, &Destination{
		Address1:   address.Street,
		Address2:   "",
		City:       address.City["Name"], //hotel.City["content"],
		State:      address.State["Name"],
		Country:    address.Country["Name"],
		PostalCode: address.ZipCode,
	})

	ret, err := json.Marshal(commonDestination)
	return string(ret), err
}

// func ConvertHotelDoRooms(rooms []*hoteldo.RoomType) (string, error) {
// 	commonRooms := &Rooms{
// 		Rooms: []*Room{},
// 	}

// 	for _, item := range rooms {
// 		commonRooms.Rooms = append(commonRooms.Rooms, &Room{
// 			Name:        item.Code,
// 			TypeName:    item.Value, //roomType.TypeDescription["content"],
// 			Description: item.Value,
// 			BedType:     "", //roomType.CharacteristicDescription["content"],
// 			Pictures:    nil,
// 			MaxChildren: 0,
// 			MaxAdults:   0,
// 			MinChildren: 0,
// 			MinAdults:   0,
// 			MaxExtraBed: 0,
// 			MaxInfant:   0,
// 			MaxPax:      0,
// 			MinPax:      0,
// 			NumOfRoom:   0,
// 		})
// 	}

// 	ret, err := json.Marshal(commonRooms)
// 	return string(ret), err
// }

func ConvertHotelDoGeneral(hotel *hoteldo.Hotel) (string, error) {

	starPos := strings.Index(hotel.Category, "Star")
	star := "0"
	if starPos > 0 {
		strings.TrimSpace(hotel.Category[:starPos-1])
	}
	commonGeneral := &General{
		Name:        hotel.Name,
		StarRating:  star,
		NumOfRooms:  ConvertStringToInt(hotel.TotalRooms),
		Url:         "",
		Emails:      []string{},
		Phones:      []string{},
		Latitude:    ConvertStringToFloat32(hotel.Address.GeoLocation["Latitude"]),
		Longitude:   ConvertStringToFloat32(hotel.Address.GeoLocation["Longitude"]),
		Remark:      "",
		ChildPolicy: nil,
		CheckIn:     hotel.CheckIn,
		CheckOut:    hotel.CheckOut,
		Image:       hotel.Image,
	}

	ret, err := json.Marshal(commonGeneral)
	return string(ret), err
}
