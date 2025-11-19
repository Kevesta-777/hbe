package utils

import "strings"

const rootUrl = "https://assets.holidaytaxis.com/imgs/default/vehicle_set/"
const rootUrlNoBackground = "https://content-room-res.s3-ap-southeast-2.amazonaws.com/transfers/"

func GetImageName(baseText string) string {

	var imgUrlRes string
	switch baseText {
	case "Private Transfer", "Private Standard Car", "Dedicated Cruise Private Standard Car":
		imgUrlRes = "private.jpg"
	case "Economy Private Transfer":
		imgUrlRes = "economic-private.jpg"
	case "Private Minivan", "Private Standard Minivan", "Dedicated Cruise Private Standard Minivan":
		imgUrlRes = "_minivan.png"
	case "Private Coach", "Private Standard Coach":
		imgUrlRes = "coach.png"
	case "Private Luxury Minivan", "Private Premium Minivan":
		imgUrlRes = "luxuryminivan.png"
	case "Private Luxury Car", "Private Premium Car", "Private Premium SUV":
		imgUrlRes = "luxury-car.png"
	case "Shuttle Transfer", "Shared Standard Shuttle":
		imgUrlRes = "shuttle1min3.jpg"
	case "Mercedes S Class", "Mercedes S-Class (or similar)":
		imgUrlRes = "mercedes-s-class.png"
	case "Mercedes E Class", "Mercedes E - Class (or similar)":
		imgUrlRes = "mercedes-e-class.png"
	case "Wheelchair Adapted Vehicle":
		imgUrlRes = "wheelchair-taxi.jpg"
	case "Business Minivan":
		imgUrlRes = "luxury-minivan.jpg"
	case "Premier Service":
		imgUrlRes = "premier.jpg"
	case "Private Minibus", "Private Standard Minibus":
		imgUrlRes = "minibus-minified.jpg"
	case "Private M.P.V. Transfer":
		imgUrlRes = "luxuryminivan.png"
	default:
		imgUrlRes = "_minivan.png"
	}
	return imgUrlRes
}


func GetImageUrlByProductType(baseText string) string {

	return rootUrl + GetImageName(baseText)
}

func GetImageUrlByProductTypeNoBackground(baseText string) string {

	return rootUrlNoBackground + GetImageName(baseText)
}

func GetImageUrlByProductTypeNoBackgroundFromUrl(imageUrl string) string {

	items := strings.Split(imageUrl, "/")

	if len(items) > 0 {

		fileName := items[len(items)-1]

		fileNameItems := strings.Split(fileName, ".")

		return rootUrlNoBackground + fileNameItems[0] + ".png"
	}

	return imageUrl
}
