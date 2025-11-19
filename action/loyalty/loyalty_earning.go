package loyalty

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *LoyaltyAction) CalculatePoints(context *model.EarningCalculationContext) {

	m.CalculatePointsPerProfile(1, context)
	m.CalculatePointsPerProfile(2, context)
	m.CalculatePointsPerProfile(3, context)
	m.CalculatePointsPerProfile(4, context)
}

func (m *LoyaltyAction) CalculatePointsPerProfile(profileId int, context *model.EarningCalculationContext) {

	loyaltyTiers := m.LoyaltyTierRepository.ListByProfile(profileId)

	for _, loyaltyTier := range loyaltyTiers {

		if loyaltyTier.AgencyId > 0 {

			fmt.Printf("Loyalty Tier %v \n", *loyaltyTier)

			m.CalculatePointsPerAccountLoyaltyTier(loyaltyTier, context)
		}
	}
}

func (m *LoyaltyAction) CalculatePointsPerAccountLoyaltyTier(loyaltyTier *repository.LoyaltyTier, context *model.EarningCalculationContext) {

	agency := m.AgencyRepository.Get(loyaltyTier.AgencyId)

	if !agency.LoyaltyActivatedAt.Valid {
		return
	}

	bookings := m.BookingRepository.ListToCalculateEarnings(
		loyaltyTier.AgencyId,
		loyaltyTier.StartEarningDate,
		loyaltyTier.EndEarningDate)

	for _, booking := range bookings {

		fmt.Printf("booking %d \n", booking.BookingId)

		if booking.LoyaltyScope == nil {
			fmt.Printf("booking %d NO LOYALTY SCOPE \n", booking.BookingId)

			// create current scope

			earningContext := m.GenerateBookingEarningContext(booking)

			fmt.Printf("CONTEXT %v \n", *earningContext)

			booking.LoyaltyScope = m.GenerateScope(earningContext)

			if booking.LoyaltyScope != nil {

				fmt.Printf("SCOPE %v \n", *booking.LoyaltyScope)

				m.BookingRepository.UpdateLoyaltyScope(booking)
			}
		}

		m.CalculatePointsPerBooking(booking, agency, context.ContextDate)
	}
}

func (m *LoyaltyAction) CalculatePointsPerBookingById(bookingId int, currentDate time.Time) {

	booking := m.BookingRepository.Get(bookingId)
	agency := m.AgencyRepository.Get(booking.AgencyId)

	m.CalculatePointsPerBooking(booking, agency, currentDate)
}

func (m *LoyaltyAction) CalculatePointsPerBooking(
	booking *repository.Booking,
	agency *repository.Agency, currentDate time.Time) {

	/*
		earningContext := &model.EarningContext{

			ProfileId:          booking.ProfileId,
			AffiliateProfileId: agency.AffiliateProfileId,
			AgencyId:           booking.AgencyId,
			UserId:             booking.UserId,

			LoyaltyTierLevel: booking.LoyaltyScope.TierLevel,

			ContextDate: func() time.Time {

				if booking.PaidAt.Valid {
					return booking.PaidAt.Time
				} else {
					return booking.CreatedAt
				}

			}(),

			Items: func() []*model.EarningContextItem {

				return []*model.EarningContextItem{
					{
						HotelId:       booking.HotelId,
						ProviderId:    booking.ProviderId,
						BookingAmount: booking.Total,
					},
				}

			}(),
		}


		calculations := m.CalculateLoyaltyEarning(earningContext, m.GenerateScope(earningContext))

	*/

	earningContext := m.GenerateBookingEarningContext(booking)

	if booking.LoyaltyScope == nil {
		booking.LoyaltyScope = m.GenerateScope(earningContext)
		m.BookingRepository.UpdateLoyaltyScope(booking)
	}

	calculations := m.CalculateLoyaltyEarning(earningContext, booking.LoyaltyScope)

	booking.PointsEarned = 0.0
	if calculations == nil {
		return
	}

	var singleLoyaltyEarning *repository.LoyaltyEarning

	for _, section := range calculations.Items[0].Sections {

		loyaltyEarning := m.LoyaltyEarningRepository.GetByObjectId(
			repository.LoyaltyEarningObjectTypeBooking,
			booking.BookingId,
			int(section.SectionType))

		if loyaltyEarning == nil {

			loyaltyEarning = &repository.LoyaltyEarning{

				AgencyId: booking.AgencyId,
				UserId:   booking.UserId,

				ObjectType: repository.LoyaltyEarningObjectTypeBooking,
				ObjectId:   booking.BookingId,

				SectionType: int(section.SectionType),

				CreatedAt: time.Now().UTC(),
			}
		}

		localCheckOut := time.Date(booking.CheckOut.Year(), booking.CheckOut.Month(), booking.CheckOut.Day(), 0, 0, 0, 0, currentDate.Location())

		if localCheckOut.Before(currentDate) {

			loyaltyEarning.Status = repository.LoyaltyEarningStatusActive
		} else {

			loyaltyEarning.Status = repository.LoyaltyEarningStatusPending
		}

		loyaltyEarning.Points = section.EarningPoints
		loyaltyEarning.ExpireAt = section.ExpirationDate

		// commented out due extra record for promotion
		//m.LoyaltyEarningRepository.Save(loyaltyEarning)

		if loyaltyEarning.SectionType == int(model.EarningCalculationItemSectionTypeBase) {
			singleLoyaltyEarning = loyaltyEarning
		}

		booking.PointsEarned += section.EarningPoints

		fmt.Printf("booking.PointsEarned %d  %v %v  localCheckOut[%v]  currentDate[%v] \n", booking.BookingId, *section, *loyaltyEarning, localCheckOut, currentDate)
	}

	if singleLoyaltyEarning != nil {
		singleLoyaltyEarning.Points = booking.PointsEarned
		m.LoyaltyEarningRepository.Save(singleLoyaltyEarning)
	}

	m.BookingRepository.UpdatePointAmountEarned(booking.BookingId, booking.PointsEarned)
}
