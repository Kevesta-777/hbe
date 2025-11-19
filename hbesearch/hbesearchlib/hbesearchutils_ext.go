package hbesearchlib

import (
	"fmt"
	"roomres/hbemodels/models"
	"strings"
)

func PostProcessProviderHotelId(providerId int, providerHotelId string) string {

	if providerId == models.Hotelbeds {

		items := strings.Split(providerHotelId, "-")

		if len(items) > 1 {

			return fmt.Sprintf("DDD-%s", items[1])
		}

		return providerHotelId
	}

	return providerHotelId
}
