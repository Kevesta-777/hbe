package main

import (
	"roomres/hbemodels/models"
)

// func main() {
// 	//clausu:xml490952
// 	//codigousu:TJYU
// 	//afiliacio:RS
// 	//secacc:123477
// 	//codusu:E32643
// 	hotelProviderSetting := hbecommon.HotelProviderSettings{
// 		ProviderId: "",
// 		UserName:   "",
// 		SecretKey:  "",
// 		SiteId:     "",
// 		ApiKey:     "",

// 		ProfileCurrency: "",
// 		ProfileCountry:  "",

// 		AuthEndPoint:       "",
// 		AuthRefreshEndPont: "",
// 		ServiceEndPoint:    "",

// 		Metadata: "",

// 		SearchEndPoint:  "110",
// 		HotelsPerBatch:  3,
// 		NumberOfThreads: 3,
// 		SmartTimeout:    3000,
// 	}
// 	hotelBookingProvoder := restel.NewHotelBookingProvider(&hotelProviderSetting)
// 	hotelBookingProvoder.SearchEndPoint()

// }

// type Provider interface {
// 	HotelBookingProvider(hotelProviderSettings *hbecommon.HotelProviderSettings) *restel.RestelClient
// }

// type ProviderImpl struct{}

// func (g ProviderImpl) HotelBookingProvider(hotelProviderSettings *hbecommon.HotelProviderSettings) *restel.RestelClient {
// 	return restel.NewHotelBookingProvider(hotelProviderSettings)
// }

// var RestelHotelBookingProvider Provider = ProviderImpl{}
//var hotelProviderSettings hbecommon.HotelProviderSettings

var RestelHotelBookingProvider models.IHotelBookingProvider //= restel.NewHotelBookingProvider(&hotelProviderSettings)
