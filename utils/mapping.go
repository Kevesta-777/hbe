package utils

import "strings"

func ProduceHBEProviderHotelCode(hbeHotelCodeTemplate, hotelCode, cityCode, stateCode, destinationCode, countryCode string) string {

	return MultiReplaceAll(
		hbeHotelCodeTemplate,
		[]string{"<hotel_code>", "<city_code>", "<state_code>", "<destination_code>", "<country_code>"},
		[]string{
			strings.ToUpper(hotelCode),
			strings.ToUpper(cityCode),
			strings.ToUpper(stateCode),
			strings.ToUpper(destinationCode),
			strings.ToUpper(countryCode),
		})
}

func ProduceSupplierOriginalHotelId(supplierHotelId string) string {

	items := strings.Split(supplierHotelId, "_")

	if len(items) > 1 {
		return items[1]
	}

	return ""
}