package attraction

import (
	"fmt"
	"roomres/model"
	"time"
)

func (m *AttractionAction) ConfirmAttractionWithoutCommission(attractionBookingDb *model.AttractionBookingDb) *model.AttractionBookingDb {

	clientReference := fmt.Sprintf("RoomRes%d", attractionBookingDb.Booking.BookingId)
	confirmRequest, confirmResponse := m.AttractionClient.MakeBooking(clientReference, attractionBookingDb.Details.BookingRequest)

	if len(confirmResponse.Errors) > 0 {
		return attractionBookingDb
	}

	// marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
	// 	ProfileId:          attractionBookingDb.Booking.ProfileId,
	// 	ProviderId:         attractionBookingDb.Booking.ProviderId,
	// 	AffiliateProfileId: attractionBookingDb.Booking.AffiliateProfileId,
	// 	AgencyId:           attractionBookingDb.Booking.AgencyId,
	// 	UserId:             attractionBookingDb.Booking.UserId,
	// 	StrategyGroupId:    attractionBookingDb.Booking.StrategyGroupId,
	// 	ProviderCost:       confirmResponse.Booking.Total,
	// 	GrossProfitOnline:  0.0,
	// })

	attractionBookingDb.Booking.ProviderBookingRef = confirmResponse.Booking.Reference

	//attractionBookingDb.Booking.ProviderTotal = confirmResponse.Booking.Total  - uncomment once api fixed
	//attractionBookingDb.Booking.Total = marginOutput.SellRate - uncomment once api fixed
	// attractionBookingDb.Booking.Commission = marginOutput.Commission
	// attractionBookingDb.Booking.CommissionPayout = marginOutput.CommissionPayout
	// attractionBookingDb.Booking.CommissionRr = marginOutput.CommissionCompany

	attractionBookingDb.Booking.UpdatedAt = time.Now().UTC()

	attractionBookingDb.Details.ConfirmationRequest = confirmRequest
	attractionBookingDb.Details.ConfirmationResponse = confirmResponse

	attractionBookingDb.UpdateAttractionDetailsBookingData()

	m.BookingRepository.Save(attractionBookingDb.Booking)

	return attractionBookingDb
}
