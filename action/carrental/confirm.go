package carrental

import (
	"fmt"
	"roomres/action/margin"
	"roomres/model"
	"time"
)

func (m *CarRentalAction) ConfirmCarRental(carrentalBookingDb *model.CarRentalBookingDb) *model.CarRentalBookingDb {

	clientReference := fmt.Sprintf("RoomRes%d", carrentalBookingDb.Booking.BookingId)
	confirmResponse := m.CarRentalClient.MakeBooking(clientReference, carrentalBookingDb.Details.BookingRequest, carrentalBookingDb.Booking.BookingId)

	if confirmResponse.VehResRSCore == nil {
		return carrentalBookingDb
	}

	vehSegmentCore := confirmResponse.VehResRSCore.VehReservation.VehSegmentCore

	marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
		ProfileId:          carrentalBookingDb.Booking.ProfileId,
		ProviderId:         carrentalBookingDb.Booking.ProviderId,
		AffiliateProfileId: carrentalBookingDb.Booking.AffiliateProfileId,
		AgencyId:           carrentalBookingDb.Booking.AgencyId,
		UserId:             carrentalBookingDb.Booking.UserId,
		StrategyGroupId:    carrentalBookingDb.Booking.StrategyGroupId,
		//ProviderCost:       vehSegmentCore.TotalCharge.EstimatedTotalAmount,
		ProviderCost:      carrentalBookingDb.Booking.ProviderTotal,
		GrossProfitOnline: 0.0,
	})

	carrentalBookingDb.Booking.ProviderBookingRef = vehSegmentCore.ConfIDs[0].ID_Context

	//carrentalBookingDb.Booking.ProviderTotal = confirmResponse.Booking.Total  - uncomment once api fixed
	//carrentalBookingDb.Booking.Total = marginOutput.SellRate - uncomment once api fixed
	carrentalBookingDb.Booking.Commission = marginOutput.Commission
	carrentalBookingDb.Booking.CommissionPayout = marginOutput.CommissionPayout
	carrentalBookingDb.Booking.CommissionRr = marginOutput.CommissionCompany

	carrentalBookingDb.Booking.UpdatedAt = time.Now().UTC()

	carrentalBookingDb.Details.ConfirmationResponse = confirmResponse

	carrentalBookingDb.UpdateCarRentalDetailsBookingData()

	m.BookingRepository.Save(carrentalBookingDb.Booking)

	return carrentalBookingDb
}
