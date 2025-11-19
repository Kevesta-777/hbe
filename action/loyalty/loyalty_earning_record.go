package loyalty

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"

	"time"
)

func (m *LoyaltyAction) CalculateManualConfirmedBooking() {

	bookings := m.LoyaltyEarningRepository.GetManualConfirmedBookingList()

	for _, booking := range bookings {

		fmt.Println("CalculateManualConfirmedBooking", len(bookings), booking.BookingId)

		m.CalculateManualConfirmedBookingPointsPerAccountLoyaltyAgency(booking, &model.EarningCalculationContext{ContextDate: utils.GetCurrentLocalCompanyTime()})
	}

}

func (m *LoyaltyAction) CalculateManualConfirmedBookingPointsPerAccountLoyaltyAgency(booking *repository.Booking, context *model.EarningCalculationContext) {

	agency := m.AgencyRepository.Get(booking.AgencyId)
	fmt.Println("agency", agency)
	if agency == nil {
		return
	}
	if !agency.IsLoyaltyActive() {
		return
	}

	fmt.Printf("booking %d \n", booking.BookingId)
	m.CalculatePointsPerManualConfirmedBooking(booking, agency, context.ContextDate)
}
func (m *LoyaltyAction) CalculatePointsPerManualConfirmedBooking(
	booking *repository.Booking,
	agency *repository.Agency, currentDate time.Time) {
	earningContext := m.GenerateBookingEarningContext(booking)
	fmt.Println("GenerateBookingEarningContext", earningContext)
	if booking.LoyaltyScope == nil {
		fmt.Printf("booking %d NO LOYALTY SCOPE \n", booking.BookingId)
		booking.LoyaltyScope = m.GenerateScope(earningContext)
		if booking.LoyaltyScope != nil {
			m.BookingRepository.UpdateLoyaltyScope(booking)
		}
	}
	calculations := m.CalculateLoyaltyEarning(earningContext, booking.LoyaltyScope)
	if calculations == nil {
		return
	}
	booking.PointsEarned = 0.0

	var singleLoyaltyEarning *repository.LoyaltyEarning

	for _, section := range calculations.Items[0].Sections {

		loyaltyEarning := &repository.LoyaltyEarning{

			AgencyId: booking.AgencyId,
			UserId:   booking.UserId,

			ObjectType: repository.LoyaltyEarningObjectTypeBooking,
			ObjectId:   booking.BookingId,

			SectionType: int(section.SectionType),

			CreatedAt: time.Now().UTC(),
		}

		loyaltyEarning.Status = repository.LoyaltyEarningStatusPending
		loyaltyEarning.Points = section.EarningPoints
		loyaltyEarning.ExpireAt = section.ExpirationDate

		if loyaltyEarning.SectionType == int(model.EarningCalculationItemSectionTypeBase) {
			singleLoyaltyEarning = loyaltyEarning
		}

		booking.PointsEarned += section.EarningPoints

		fmt.Printf("booking.PointsEarned %d  %v %v \n", booking.BookingId, *section, *loyaltyEarning)
	}

	if singleLoyaltyEarning != nil {
		singleLoyaltyEarning.Points = booking.PointsEarned
		m.LoyaltyEarningRepository.Save(singleLoyaltyEarning)
	}

	m.BookingRepository.UpdatePointAmountEarned(booking.BookingId, booking.PointsEarned)
}
