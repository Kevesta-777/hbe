package integration

import (
	"encoding/json"

	"roomres/hoteldataimport/ta"
)

func ConvertTAImages(product *ta.ProductInfo) (string, error) {
	commonImages := &Images{
		Images: []*Image{},
	}

	for idx, propertyImage := range product.PropertyImage {
		isPrimary := false
		if idx == 0 {
			isPrimary = true
		}

		commonImages.Images = append(commonImages.Images, &Image{
			Primary:      isPrimary,
			Name:         propertyImage.Caption,
			Url:          propertyImage.ActualSize,
			ThumbnailUrl: propertyImage.Thumbnail,
		})
	}

	ret, err := json.Marshal(commonImages)
	return string(ret), err
}

func ConvertTADescriptions(product *ta.ProductInfo) (string, error) {
	commonDescriptions := &Descriptions{
		Descriptions: []*Description{},
	}

	commonDescriptions.Descriptions = append(commonDescriptions.Descriptions, &Description{
		Type: "primary",
		Body: product.VendorDescription,
	})

	ret, err := json.Marshal(commonDescriptions)
	return string(ret), err
}

// func ConvertTAFacilities(
// 	facilities []*ta.Facility,
// ) (string, error) {
// 	commonFacilities := &Facilities{
// 		Facilities: []*Facility{},
// 	}

// 	for _, item := range facilities {
// 		commonFacilities.Facilities = append(commonFacilities.Facilities, &Facility{
// 			Name:     item.Name,
// 			Category: item.Id,
// 			Url:      item.Image,
// 		})
// 	}

// 	ret, err := json.Marshal(commonFacilities)
// 	return string(ret), err
// }

func ConvertTADestinations(product *ta.ProductInfo) (string, error) {
	commonDestination := &Destinations{
		Destinations: []*Destination{},
	}

	commonDestination.Destinations = append(commonDestination.Destinations, &Destination{
		Address1:   product.VendorAddress1,
		Address2:   product.VendorAddress2,
		City:       product.VendorCity, //hotel.City["content"],
		State:      product.VendorState,
		Country:    product.VendorCountryISO,
		PostalCode: product.VendorZip,
	})

	ret, err := json.Marshal(commonDestination)
	return string(ret), err
}

func ConvertTARooms(products []*ta.ProductInfo) (string, error) {
	commonRooms := &Rooms{
		Rooms: []*Room{},
	}

	for _, item := range products {
		commonRooms.Rooms = append(commonRooms.Rooms, &Room{
			Name:        item.ProductName,
			TypeName:    item.RoomType, //roomType.TypeDescription["content"],
			Description: item.ProductDetails,
			BedType:     "", //roomType.CharacteristicDescription["content"],
			Pictures:    nil,
			MaxChildren: item.ChildAge,
			MaxAdults:   0,
			MinChildren: 0,
			MinAdults:   0,
			MaxExtraBed: 0,
			MaxInfant:   0,
			MaxPax:      item.MaximumOccupancy,
			MinPax:      0,
			NumOfRoom:   0,
		})
	}

	ret, err := json.Marshal(commonRooms)
	return string(ret), err
}

func ConvertTAGeneral(product *ta.ProductInfo) (string, error) {

	commonGeneral := &General{
		Name:        product.VendorName,
		StarRating:  ConvertIntToString(product.HotelRating),
		NumOfRooms:  0,
		Url:         "",
		Emails:      []string{},
		Phones:      []string{},
		Latitude:    ConvertStringToFloat32(product.Latitude),
		Longitude:   ConvertStringToFloat32(product.Longitude),
		Remark:      "",
		ChildPolicy: nil,
		Image:       product.VendorImage,
		Thumbnail:   product.VendorImage,
	}

	ret, err := json.Marshal(commonGeneral)
	return string(ret), err
}
