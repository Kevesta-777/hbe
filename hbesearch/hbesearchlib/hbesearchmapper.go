package hbesearchlib

import (
	"fmt"
	"roomres/hbemodels/models"

	//repository "roomres/repository"
	"math"
	"strconv"
)

func MapHotelSearchItemsToSearchResponse(selectedPriceCategories *models.PriceCategories, numRequestedRooms int, hotelSearchItems *models.HotelSearchItems, searchResponse *models.SearchResponse) {

	searchResponse.Meta = &models.SearchResponseMetaData{
		TotalHotels:     0,
		AvailableHotels: 0,
		MaxPrice:        100000,
		MinPrice:        0,
		Recommendations: false,
		EanCsid:         "",
	}

	var lowestPrice float32 = math.MaxFloat32
	var highestPrice float32 = -math.MaxFloat32

	searchResponse.Body = []*models.SearchResponseHotel{}

	for _, hotelSearchItem := range hotelSearchItems.Items {

		searchResponseHotel := &models.SearchResponseHotel{}

		MapHotelSearchItemToSearchResponseHotel(numRequestedRooms, hotelSearchItem, searchResponseHotel)

		searchResponse.Body = append(searchResponse.Body, searchResponseHotel)

		if lowestPrice > hotelSearchItem.LowestPrice {
			lowestPrice = hotelSearchItem.LowestPrice
		}

		if highestPrice < hotelSearchItem.HighestPrice {
			highestPrice = hotelSearchItem.HighestPrice
		}

		if hotelSearchItem.IsRecommendation || hotelSearchItem.IsSingleHotel {
			searchResponse.Meta.Recommendations = true
		}
	}

	if lowestPrice != math.MaxFloat32 {
		searchResponse.Meta.MinPrice = lowestPrice
	}

	if highestPrice != -math.MaxFloat32 {
		searchResponse.Meta.MaxPrice = highestPrice
	}
}

func MapHotelSearchItemToSearchResponseHotel(numRequestedRooms int, hotelSearchItem *models.HotelSearchItem, searchResponseHotel *models.SearchResponseHotel) {

	hotelId, err := strconv.Atoi(hotelSearchItem.SystemHotelId)

	if err != nil {
		panic(err)
	}

	searchResponseHotel.HotelId = hotelId
	searchResponseHotel.IsRecommendation = hotelSearchItem.IsRecommendation
	searchResponseHotel.Name = hotelSearchItem.HotelData.Name
	searchResponseHotel.StarRating = hotelSearchItem.HotelData.StarRating
	searchResponseHotel.GuestOverallRating = hotelSearchItem.HotelBasicInfo.GuestOverallRating
	searchResponseHotel.Address = fmt.Sprintf("%s, %s",
		hotelSearchItem.HotelData.Address1,
		hotelSearchItem.HotelData.Address2)
	searchResponseHotel.Address1 = hotelSearchItem.HotelData.Address1
	searchResponseHotel.Address2 = hotelSearchItem.HotelData.Address2
	searchResponseHotel.City = hotelSearchItem.HotelData.City
	searchResponseHotel.Country = hotelSearchItem.HotelData.Country
	searchResponseHotel.State = hotelSearchItem.HotelData.State
	searchResponseHotel.Lat = fmt.Sprintf("%.6f", hotelSearchItem.HotelData.Lat)
	searchResponseHotel.Lon = fmt.Sprintf("%.6f", hotelSearchItem.HotelData.Lon)

	searchResponseHotel.Images = []*models.HotelImage{}
	var defaultHotelImage *models.HotelImage
	for _, hotelImageData := range hotelSearchItem.HotelData.HotelImages {

		hotelImage := &models.HotelImage{
			ImageUrl:     hotelImageData.GetImageUrl(),
			ImageFullUrl: hotelImageData.GetImageUrl(),
			Caption:      hotelImageData.Caption,
			Default:      hotelImageData.DefaultImage,
		}

		if hotelImageData.DefaultImage {
			defaultHotelImage = hotelImage
		} else {
			searchResponseHotel.Images = append(searchResponseHotel.Images, hotelImage)
		}
	}

	if defaultHotelImage != nil {
		searchResponseHotel.Images = append([]*models.HotelImage{defaultHotelImage}, searchResponseHotel.Images...)
	}

	searchResponseHotel.Attributes = []*models.HotelAttribute{}
	for _, hotelAttributeData := range hotelSearchItem.HotelData.HotelAttributes {

		hotelAttribute := &models.HotelAttribute{
			Id:          hotelAttributeData.AttributeId,
			Type:        hotelAttributeData.Type,
			SubType:     hotelAttributeData.SubType,
			Description: hotelAttributeData.AttributeDesc,
		}

		searchResponseHotel.Attributes = append(searchResponseHotel.Attributes, hotelAttribute)
	}

	if hotelSearchItem.Ota != nil {

		searchResponseHotel.TripAdvisorRating = hotelSearchItem.Ota.TripAdvisorRating
		searchResponseHotel.TripAdvisorRatingUrl = hotelSearchItem.Ota.GetTripAdvisorRatingUrl()
		searchResponseHotel.TripAdvisorReviewCount = hotelSearchItem.Ota.TripAdvisorReviewCount

		searchResponseHotelRate := &models.SearchResponseHotelRate{}
		MapRateToSearchResponseHotelRate(numRequestedRooms, hotelSearchItem, hotelSearchItem.Ota, searchResponseHotelRate)
		searchResponseHotel.Ota = searchResponseHotelRate
	}

	if hotelSearchItem.PayAtHotel != nil {

		searchResponseHotelRate := &models.SearchResponseHotelRate{}
		MapRateToSearchResponseHotelRate(numRequestedRooms, hotelSearchItem, hotelSearchItem.PayAtHotel, searchResponseHotelRate)
		searchResponseHotel.PayAtHotel = searchResponseHotelRate
	}

	if hotelSearchItem.SelectedNet != nil {

		searchResponseHotel.ExternalRef = hotelSearchItem.SelectedNet.CustomTag

		searchResponseHotelRate := &models.SearchResponseHotelRate{}
		MapRateToSearchResponseHotelRate(numRequestedRooms, hotelSearchItem, hotelSearchItem.SelectedNet, searchResponseHotelRate)
		searchResponseHotel.Net = searchResponseHotelRate
	}
}

func MapRateToSearchResponseHotelRate(
	numRequestedRooms int,
	hotelSearchItem *models.HotelSearchItem,
	hotel *models.Hotel,
	searchResponseHotelRate *models.SearchResponseHotelRate) {

	surcharges := []*models.ExtraRate{}
	fees := []*models.ExtraRate{}

	for _, surcharge := range hotel.CheapestRoom.Taxes {

		surcharges = append(surcharges, &models.ExtraRate{
			Type:        surcharge.Type,
			Amount:      surcharge.Amount,
			Description: surcharge.Name,
		})
	}

	for _, hotelFee := range hotel.CheapestRoom.Surcharges {

		fees = append(surcharges, &models.ExtraRate{
			Type:        hotelFee.Type,
			Amount:      hotelFee.Amount,
			Description: hotelFee.Name,
		})
	}

	searchResponseHotelRate.ProviderId = hotel.ProviderId
	searchResponseHotelRate.ShortRef = hotel.CheapestRoom.ShortRef
	searchResponseHotelRate.Ref = hotel.CheapestRoom.Ref
	searchResponseHotelRate.Description = hotel.CheapestRoom.Description
	searchResponseHotelRate.IncludesBreakfast = hotel.CheapestRoom.Breakfast
	searchResponseHotelRate.NonRefundable = hotel.CheapestRoom.NonRefundable
	searchResponseHotelRate.Promo = hotel.CheapestRoom.Promo
	searchResponseHotelRate.PricePerNight = hotel.CheapestRoom.Rate.PerNight*float32(numRequestedRooms) +
		hotel.CheapestRoom.Rate.SurchargeTotal/float32(hotelSearchItem.Los)
	searchResponseHotelRate.PricePerNightBase = hotel.CheapestRoom.Rate.PerNightBase
	searchResponseHotelRate.SurchargeTotal = hotel.CheapestRoom.Rate.SurchargeTotal
	searchResponseHotelRate.Total = hotel.CheapestRoom.Rate.Total + hotel.CheapestRoom.Rate.SurchargeTotal
	searchResponseHotelRate.CommissionableTotal = hotel.CheapestRoom.Rate.CommissionableTotal
	searchResponseHotelRate.Commission = hotel.CheapestRoom.Rate.GrossProfitOnline
	searchResponseHotelRate.CommissionPerNight = searchResponseHotelRate.Commission / float32(hotelSearchItem.Los)

	searchResponseHotelRate.LoyaltyPoints = hotel.CheapestRoom.Rate.LoyaltyPoints
	searchResponseHotelRate.EarningRate = hotel.CheapestRoom.Rate.EarningRate
	searchResponseHotelRate.CommissionMessage = hotel.CheapestRoom.Rate.CommissionMessage

	searchResponseHotelRate.Nights = hotelSearchItem.Los
	searchResponseHotelRate.CancellationPolicy = hotel.CheapestRoom.CancellationPolicy
	searchResponseHotelRate.FreeCancellation = hotel.CheapestRoom.FreeCancellationPolicy
	searchResponseHotelRate.MaxOccupancy = hotel.CheapestRoom.NormalBeddingOccupancy +
		hotel.CheapestRoom.ExtraBeddingOccupancy
	searchResponseHotelRate.NumAvailable = hotel.CheapestRoom.RemainingRooms
	searchResponseHotelRate.Surcharges = surcharges
	searchResponseHotelRate.HotelFees = fees
}
