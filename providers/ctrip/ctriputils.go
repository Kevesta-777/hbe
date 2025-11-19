package ctrip

import (
	"fmt"
	roomresutils "roomres/utils"
	"strings"
)

const (
	CtripHotelPrefix string = "ctrip_"
)

func ExtractCtripHotelId(fullHotelId string) (hotelId string, cityCode string, international bool) {

	supplierHotelId := roomresutils.ExtractSupplierHotelId(CtripHotelPrefix, fullHotelId)

	items := strings.Split(supplierHotelId, "-")

	hotelId = items[0]

	if len(items) > 1 {
		cityCode = items[1]
		international = (items[2] == "1")
	}

	return
}

func GenerateCtripHotelId(hotelId string, cityCode string, international bool) string {
	return roomresutils.GenerateSupplierHotelId(CtripHotelPrefix, fmt.Sprintf("%s-%s-%s", hotelId, cityCode, func()string{
			if international {
				return "1"
			} else {
				return "0"
			}
		}()))
}
