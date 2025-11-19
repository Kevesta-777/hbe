package integration

import (
	"encoding/json"

	"roomres/hoteldataimport/gta"
)

func ConvertGtaImages(images []*gta.ImageLink) (string, error) {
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
			Name:         image.Text,
			Url:          image.Image,
			ThumbnailUrl: image.ThumbNail,
		})
	}

	ret, err := json.Marshal(commonImages)
	return string(ret), err
}

func ConvertGtaDescriptions(reports *gta.Reports) (string, error) {
	commonDescriptions := &Descriptions{
		Descriptions: []*Description{},
	}

	for _, report := range reports.Report {
		Type := "primary"
		if report.Type != "general" {
			Type = "secondary"
		}
		commonDescriptions.Descriptions = append(commonDescriptions.Descriptions, &Description{
			Type: Type,
			Body: report.Value,
		})
	}

	ret, err := json.Marshal(commonDescriptions)
	return string(ret), err
}

func ConvertGtaFacilities(
	facilities []*gta.Facility,
) (string, error) {
	commonFacilities := &Facilities{
		Facilities: []*Facility{},
	}

	for _, item := range facilities {
		commonFacilities.Facilities = append(commonFacilities.Facilities, &Facility{
			Name:     item.Value,
			Category: "",
		})
	}

	ret, err := json.Marshal(commonFacilities)
	return string(ret), err
}

func ConvertGtaDestinations(hotel *gta.Hotel) (string, error) {
	commonDestination := &Destinations{
		Destinations: []*Destination{},
	}

	AddressLines := hotel.HotelInformation.AddressLines
	commonDestination.Destinations = append(commonDestination.Destinations, &Destination{
		Address1:   AddressLines["AddressLine1"],
		Address2:   AddressLines["AddressLine2"],
		City:       hotel.City["Value"], //hotel.City["content"],
		State:      "",
		Country:    AddressLines["AddressLine3"],
		PostalCode: AddressLines["PostalCode"],
	})

	ret, err := json.Marshal(commonDestination)
	return string(ret), err
}

func ConvertGtaRooms(rooms []*gta.RoomType) (string, error) {
	commonRooms := &Rooms{
		Rooms: []*Room{},
	}

	for _, item := range rooms {
		commonRooms.Rooms = append(commonRooms.Rooms, &Room{
			Name:        item.Code,
			TypeName:    item.Value, //roomType.TypeDescription["content"],
			Description: item.Value,
			BedType:     "", //roomType.CharacteristicDescription["content"],
			Pictures:    nil,
			MaxChildren: 0,
			MaxAdults:   0,
			MinChildren: 0,
			MinAdults:   0,
			MaxExtraBed: 0,
			MaxInfant:   0,
			MaxPax:      0,
			MinPax:      0,
			NumOfRoom:   0,
		})
	}

	ret, err := json.Marshal(commonRooms)
	return string(ret), err
}

func ConvertGtaGeneral(hotel *gta.Hotel) (string, error) {

	hotelInformation := hotel.HotelInformation
	AddressLines := hotelInformation.AddressLines
	commonGeneral := &General{
		Name:        hotel.Item["Value"],
		StarRating:  hotelInformation.StarRating,
		NumOfRooms:  ConvertStringToInt(hotelInformation.RoomTypes.RoomCount),
		Url:         AddressLines["WebSite"],
		Emails:      []string{AddressLines["EmailAddress"]},
		Phones:      []string{AddressLines["Telephone"]},
		Latitude:    ConvertStringToFloat32(hotelInformation.GeoCodes["Latitude"]),
		Longitude:   ConvertStringToFloat32(hotelInformation.GeoCodes["Longitude"]),
		Remark:      "",
		ChildPolicy: nil,
	}

	ret, err := json.Marshal(commonGeneral)
	return string(ret), err
}
