package integration

import (
	"encoding/json"

	"roomres/hoteldataimport/webbed"
)

func ConvertWebBedImages(images []*webbed.Image) (string, error) {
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
			Name:         image.Id,
			Url:          "http://www.sunhotels.net/Sunhotels.net/HotelInfo/hotelImage.aspx?id=" + image.Id + "&full=1",
			ThumbnailUrl: "http://www.sunhotels.net/Sunhotels.net/HotelInfo/hotelImage.aspx?id=" + image.Id,
		})
	}

	ret, err := json.Marshal(commonImages)
	return string(ret), err
}

func ConvertWebBedDescriptions(description string) (string, error) {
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

func ConvertWebBedFacilities(
	facilities []*webbed.Feature,
) (string, error) {
	commonFacilities := &Facilities{
		Facilities: []*Facility{},
	}

	for _, item := range facilities {
		commonFacilities.Facilities = append(commonFacilities.Facilities, &Facility{
			Name:     item.Name,
			Category: item.Name,
		})
	}

	ret, err := json.Marshal(commonFacilities)
	return string(ret), err
}

func ConvertWebBedDestinations(hotel *webbed.Hotel) (string, error) {
	commonDestination := &Destinations{
		Destinations: []*Destination{},
	}

	commonDestination.Destinations = append(commonDestination.Destinations, &Destination{
		Address1:    hotel.Address1,
		Address2:    hotel.Address2,
		City:        hotel.City, //hotel.City["content"],
		State:       hotel.State,
		Country:     hotel.Country,
		CountryCode: hotel.CountryCode,
		PostalCode:  hotel.ZipCode,
		TimeZone:    hotel.TimeZone,
	})

	ret, err := json.Marshal(commonDestination)
	return string(ret), err
}

func ConvertWebBedRooms(roomTypes []*webbed.RoomType) (string, error) {
	commonRooms := &Rooms{
		Rooms: []*Room{},
	}

	for _, item := range roomTypes {
		commonRooms.Rooms = append(commonRooms.Rooms, &Room{
			Name:        item.RoomType,
			TypeName:    item.RoomType, //roomType.TypeDescription["content"],
			Description: item.RoomType,
			BedType:     "", //roomType.CharacteristicDescription["content"],
			Pictures:    nil,
			MaxChildren: 0,
			MaxAdults:   item.Rooms[0].Beds,
			MinChildren: 0,
			MinAdults:   0,
			MaxExtraBed: item.Rooms[0].Extrabeds,
			MaxInfant:   0,
			MaxPax:      item.Rooms[0].Beds + item.Rooms[0].Extrabeds,
			MinPax:      0,
			NumOfRoom:   len(item.Rooms),
		})
	}

	ret, err := json.Marshal(commonRooms)
	return string(ret), err
}

func ConvertWebBedGeneral(hotel *webbed.Hotel) (string, error) {

	image := ""
	if len(hotel.Images) > 0 {
		image = "http://www.sunhotels.net/Sunhotels.net/HotelInfo/hotelImage.aspx?id=" + hotel.Images[0].Id
	}
	commonGeneral := &General{
		Name:        hotel.Name,
		StarRating:  hotel.Classification,
		NumOfRooms:  len(hotel.RoomTypes),
		Url:         "",
		Emails:      []string{},
		Phones:      []string{},
		Latitude:    ConvertStringToFloat32(hotel.Latitude),
		Longitude:   ConvertStringToFloat32(hotel.Longitude),
		Remark:      "",
		ChildPolicy: nil,
		CheckIn:     "",
		CheckOut:    "",
		Image:       image,
	}

	ret, err := json.Marshal(commonGeneral)
	return string(ret), err
}
