package integration

import (
	"encoding/json"
	"fmt"
	"roomres/utils"
	"strconv"
	"strings"

	"roomres/hoteldataimport/agoda"
)

func ConvertAgodaImages(images []*agoda.Image) (string, error) {
	commonImages := &Images{
		Images: []*Image{},
	}

	for idx, image := range images {
		isPrimary := true
		if idx > 0 {
			isPrimary = false
		}

		commonImages.Images = append(commonImages.Images, &Image{
			Primary: isPrimary,
			Name:    image.Caption,
			Url:     image.URL,
		})
	}

	ret, err := json.Marshal(commonImages)
	return string(ret), err
}

func ConvertAgodaDescription(description *agoda.Description) (string, error) {
	commonDescriptions := &Descriptions{
		Descriptions: []*Description{},
	}

	commonDescriptions.Descriptions = append(commonDescriptions.Descriptions, &Description{
		Type: "primary",
		Body: description.Overview,
	})

	ret, err := json.Marshal(commonDescriptions)
	return string(ret), err
}

func ConvertAgodaFacilities(facilities []*agoda.Facility) (string, error) {
	commonFacilities := &Facilities{
		Facilities: []*Facility{},
	}

	for _, item := range facilities {
		commonFacilities.Facilities = append(commonFacilities.Facilities, &Facility{
			Name:     item.PropertyName,
			Category: item.GroupName,
		})
	}

	ret, err := json.Marshal(commonFacilities)
	return string(ret), err
}

func ConvertAgodaDestination(address *agoda.Address) (string, error) {
	commonDestination := &Destinations{
		Destinations: []*Destination{},
	}

	commonDestination.Destinations = append(commonDestination.Destinations, &Destination{
		Address1:   address.Address1,
		Address2:   address.Address2,
		City:       address.City,
		State:      address.State,
		Country:    address.Country,
		PostalCode: address.PostalCode,
	})

	ret, err := json.Marshal(commonDestination)
	return string(ret), err
}

func ConvertAgodaRooms(rooms []*agoda.RoomType) (string, error) {
	commonRooms := &Rooms{
		Rooms: []*Room{},
	}

	var convFunc = func(valueString string) int {
		value, _ := strconv.Atoi(valueString)
		return value
	}

	var prepareImage = func(baseUrl string) string {

		items := strings.Split(baseUrl, "?")

		preparedUrl := baseUrl

		if len(items) > 1 {

			preparedUrl = fmt.Sprintf("%s?%s", items[0], "s=412x")
		}

		return utils.MakeUrlSecure(preparedUrl)
	}

	for _, item := range rooms {
		commonRooms.Rooms = append(commonRooms.Rooms, &Room{
			Code:        item.RoomTypeId,
			Name:        item.StandardCaption,
			TypeName:    item.RoomTypeName,
			Description: "",
			BedType:     item.BedType,
			Pictures:    []string{prepareImage(item.RoomTypePicture)},
			MaxAdults:   convFunc(item.MaxOccupancyPerRoom) - convFunc(item.MaxChildren),
			MaxChildren: convFunc(item.MaxChildren),
			MaxExtraBed: convFunc(item.MaxExtraBed),
			MaxInfant:   convFunc(item.MaxInfant),
			MaxPax:      convFunc(item.MaxOccupancyPerRoom),
			NumOfRoom:   convFunc(item.RoomNo),

			Images: func() []*RoomImage {

				images := []*RoomImage{}

				if item.RoomTypePicture != "" {

					images = append(images, &RoomImage{
						Primary: true,
						Caption: item.StandardCaption,
						Urls:    []*RoomImageUrl{{ImageUrl: prepareImage(item.RoomTypePicture)}},
					})
				}

				return images
			}(),

			MaxOccupancy: func() *MaxOccupancy {

				maxOccupancy := &MaxOccupancy{}

				if convFunc(item.MaxOccupancyPerRoom) > 0 {

					maxOccupancy.Total = convFunc(item.MaxOccupancyPerRoom)
					maxOccupancy.Adults = convFunc(item.MaxOccupancyPerRoom) - convFunc(item.MaxChildren)
					maxOccupancy.Children = convFunc(item.MaxChildren)
				} else {
					return nil
				}

				return maxOccupancy
			}(),

			RoomSize: func() *RoomSize {

				roomSize := &RoomSize{}

				if item.RoomSize != "" {

					rS, err := strconv.Atoi(item.RoomSize)

					if err == nil {

						roomSize.SquareMeters = float32(rS)
						roomSize.SquareFeets = utils.SquareMetersToSquareFeets * roomSize.SquareMeters
					} else {
						return nil
					}

				} else {
					return nil
				}

				if roomSize.SquareMeters == 0 {
					return nil
				}

				return roomSize
			}(),

			Views: func() []*RoomView {

				views := []*RoomView{}

				if item.Views != "" {

					views = append(views, &RoomView{
						Id:   "",
						Name: item.Views,
					})
				}

				return views
			}(),
		})
	}

	ret, err := json.Marshal(commonRooms)
	return string(ret), err
}

func ConvertAgodaGeneral(hotel *agoda.Hotel) (string, error) {
	commonGeneral := &General{
		Name:       hotel.HotelName,
		StarRating: hotel.StarRating,
		NumOfRooms: 0,
		Url:        hotel.HotelUrl,
		Latitude:   ConvertStringToFloat32(hotel.Latitude),
		Longitude:  ConvertStringToFloat32(hotel.Longitude),
		Remark:     hotel.Remark,
		ChildPolicy: &ChildPolicy{
			ChildrenAgeFrom:  hotel.ChildrenAgeFrom,
			ChildrenAgeTo:    hotel.ChildrenAgeTo,
			ChildrenStayFree: hotel.ChildrenStayFree,
			InfantAge:        hotel.InfantAge,
		},
	}

	ret, err := json.Marshal(commonGeneral)
	return string(ret), err
}
