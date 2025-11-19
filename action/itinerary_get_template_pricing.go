package action

import (
	"roomres/action/margin"
	"roomres/model/itinerarytemplatepricing"
	"roomres/repository"
)

func (m *ItineraryAction) GenerateTemplatePricing(profileId, agencyId, userId int, itinerary *repository.Itinerary) {

	templatePricing := &itinerarytemplatepricing.Itinerary{
		Id:       itinerary.Id,
		Total:    0,
		Bookings: []*itinerarytemplatepricing.Booking{},
	}

	agencyBasic := m.AgencyRepository.GetBasic(agencyId)

	for _, booking := range itinerary.Bookings {

		marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          profileId,
			ProviderId:         booking.ProviderId,
			AffiliateProfileId: agencyBasic.AffiliateProfileId,
			AgencyId:           agencyId,
			UserId:             booking.UserId,
			StrategyGroupId:    booking.StrategyGroupId,
			ProviderCost:       booking.ProviderTotal,
			GrossProfitOnline:  booking.Commission,
		})

		templateBooking := &itinerarytemplatepricing.Booking{
			Id:    booking.BookingId,
			Total: marginOutput.SellRate,
		}

		booking.TemplatePricing = templateBooking

		templatePricing.Total += templateBooking.Total
		templatePricing.Bookings = append(templatePricing.Bookings, templateBooking)
	}

	for _, booking := range itinerary.TransferBookings {

		marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          profileId,
			ProviderId:         HolidayTaxisProviderId,
			AffiliateProfileId: agencyBasic.AffiliateProfileId,
			AgencyId:           agencyId,
			UserId:             booking.UserId,
			StrategyGroupId:    0,
			ProviderCost:       booking.ProviderTotal,
			GrossProfitOnline:  0.0,
		})

		templateBooking := &itinerarytemplatepricing.Booking{
			Id:    booking.Id,
			Total: marginOutput.SellRate,
		}

		booking.TemplatePricing = templateBooking

		templatePricing.Total += templateBooking.Total
		templatePricing.Bookings = append(templatePricing.Bookings, templateBooking)
	}

	for _, booking := range itinerary.AttractionBookings {

		marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          profileId,
			ProviderId:         booking.ProviderId,
			AffiliateProfileId: agencyBasic.AffiliateProfileId,
			AgencyId:           agencyId,
			UserId:             booking.UserId,
			StrategyGroupId:    booking.StrategyGroupId,
			ProviderCost:       booking.ProviderTotal,
			GrossProfitOnline:  0.0,
		})

		templateBooking := &itinerarytemplatepricing.Booking{
			Id:    booking.BookingId,
			Total: marginOutput.SellRate,
		}

		booking.TemplatePricing = templateBooking

		templatePricing.Total += templateBooking.Total
		templatePricing.Bookings = append(templatePricing.Bookings, templateBooking)
	}

	itinerary.TemplatePricing = templatePricing
}
