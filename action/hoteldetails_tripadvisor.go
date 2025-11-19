package action

/*
func (m *HotelDetailAction) GetTripAdvisorInfo(hotelId int) *model.TripAdvisorInfo {


	var hotelMappings = m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(18, hotelId)

	if hotelMappings != nil && len(hotelMappings) > 0 {

		rapidHotelId, err := strconv.ParseInt(utils.MultiReplace(hotelMappings[0].SupplierId, "rap_", ""), 10, 64)

		if err == nil {
			return m.GetTripAdvisorInfoByRapidHotelId(rapidHotelId)
		}
	}

	return nil
}

*/

/*
func (m *HotelDetailAction) GetTripAdvisorInfoByRapidHotelId(rapidHotelId int64) *model.TripAdvisorInfo {

	var rapidSpecific = m.RapidHotelSpecificRepository.Get(rapidHotelId)

	if rapidSpecific != nil {

		return &model.TripAdvisorInfo{
			TripAdvisorId:  rapidSpecific.TripadvisorId,
			Rating:         rapidSpecific.Rating,
			RatingImageUrl: rapidSpecific.RatingImageUrl,
			Counter:        rapidSpecific.Counting,
		}
	}

	return nil
}

*/
