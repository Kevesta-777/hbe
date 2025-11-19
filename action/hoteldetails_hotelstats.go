package action

import (
	"fmt"
	"roomres/model"
)

func (m *HotelDetailAction) GetHotelStat(hotelId int) *model.HotelStat {

	var hotelStat = m.HotelStatRepository.Get(hotelId)

	if hotelStat != nil {

		return &model.HotelStat{
			AgenciesBooked: hotelStat.AgenciesBooked,
			TotalBookings:  hotelStat.TotalBookings,
		}
	}

	return nil
}

func(m *HotelDetailAction) GetHotelProviderStat(hotelId int) []*model.HotelProviderStat {

	result := []*model.HotelProviderStat{}

	hotelProviderStats := m.HotelStatRepository.ListHotelProviderStat(hotelId)

	for _, stat := range hotelProviderStats {

		result = append(result, &model.HotelProviderStat{
			ProviderId:  stat.ProviderId,
			NumSearches: stat.NumSearches,
			MinPrice:    func()string{

				if stat.MinPrice.Valid {
					value := float32(stat.MinPrice.Float64)
					return fmt.Sprintf("%.2f", value)
				}

				return ""
			}(),
		})
	}

	return result
}