package booking

import (
	"roomres/hbemodels/models"
	"roomres/repository"
)

func mapping_searchblockresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	searchResponse *SearchBlockResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	settings *BookingSettings,
) {

	los := hbeHotelSearchRequest.GetLos()

	for _, hotelItem := range searchResponse.Result {
		hbeHotel := &models.Hotel{}

		mapping_block_to_hbe(
			commissionProvider,
			repositoryFactory,
			hbeHotelSearchRequest,
			hotelItem,
			hbeHotel,
			los,
			settings,
		)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func mapping_searchhotelresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	repositoryFactory *repository.RepositoryFactory,
	searchResponse *SearchHotelResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	settings *BookingSettings,
) {

	los := hbeHotelSearchRequest.GetLos()

	for _, hotelItem := range searchResponse.Result {
		hbeHotel := &models.Hotel{}

		mapping_hotel_to_hbe(
			commissionProvider,
			repositoryFactory,
			hbeHotelSearchRequest,
			hotelItem,
			hbeHotel,
			los,
			settings,
		)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}
