package action

import (
	"encoding/json"
	"fmt"
	"roomres/action/deferred"
	"roomres/model"
	"roomres/providers/directsupplier"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *ItineraryAction) RecalculateItineraryById(itineraryId int) *repository.Itinerary {

	itinerary := m.LoadItinerary(itineraryId)

	return m.RecalculateItinerary(itinerary)
}

func (m *ItineraryAction) UpdateBookingForPayByDate(deferRuleContext *deferred.DeferRuleContext, booking *repository.Booking, itinerary *repository.Itinerary, cancellationDeadline string, providerExt string) int {
	DeferPayInDays := 0

	if cancellationDeadline != "" {
		deferRuleContext, DeferPayInDays = m.DeferRuleAction.GetDeferPayInDaysWithContextCxlDeadline(
			deferRuleContext,
			m.Context.Profile.Id, booking.ProviderId, providerExt, itinerary.AgencyId,
			cancellationDeadline)
		//payByDate := deferRuleContext.CurrentDate.AddDate(0, 0, DeferPayInDays)
	}

	if deferRuleContext == nil {
		fmt.Println("UpdateBookingForPayByDate -> deferRuleContext is null ", itinerary.Code, booking.BookingId, DeferPayInDays)
	}

	booking.PayByDate = func() utils.NullTime {
		if DeferPayInDays == 0 {
			return utils.NullTime{}
		}
		date := utils.NullTime{}
		date.Valid = true
		date.Time = deferRuleContext.CurrentDate.AddDate(0, 0, DeferPayInDays)
		return date
	}()
	//m.BookingRepository.Save(booking)
	m.BookingRepository.UpdatePayByDate(booking.BookingId, booking.PayByDate)
	return DeferPayInDays
}

func (m *ItineraryAction) UpdateTransferBookingForPayByDate(deferRuleContext *deferred.DeferRuleContext, booking *repository.TransferBooking, itinerary *repository.Itinerary, cancellationDeadline string) int {
	DeferPayInDays := 0

	if cancellationDeadline != "" {
		deferRuleContext, DeferPayInDays = m.DeferRuleAction.GetDeferPayInDaysWithContextCxlDeadline(
			deferRuleContext,
			m.Context.Profile.Id, booking.ProviderId, "", itinerary.AgencyId,
			cancellationDeadline)
	}

	if deferRuleContext == nil {
		fmt.Println("UpdateTransferBookingForPayByDate -> deferRuleContext is null ", itinerary.Code, booking.Id, DeferPayInDays)
	}

	booking.PayByDate = func() utils.NullTime {
		if DeferPayInDays == 0 {
			return utils.NullTime{}
		}
		date := utils.NullTime{}
		date.Valid = true
		date.Time = deferRuleContext.CurrentDate.AddDate(0, 0, DeferPayInDays)
		return date
	}()
	m.TransferBookingRepository.Save(booking)
	return DeferPayInDays
}

func (m *ItineraryAction) RecalculateItinerary(itinerary *repository.Itinerary) *repository.Itinerary {

	agency := m.AgencyRepository.Get(itinerary.AgencyId)
	var deferRuleContext *deferred.DeferRuleContext
	//DeferPayInDays := 0
	//newDeferPayInDays := 0
	firstCheckIn := utils.NullTime{}
	lastCheckIn := utils.NullTime{}
	hotelNames := []string{}

	var (
		itineraryTotal          float32
		depositTotal            float32
		cancellationDeadline    string
		itineraryDeferPayInDays int  = 0
		allExpired              bool = true
	)

	itineraryTotal = 0
	depositTotal = 0

	for i, booking := range itinerary.Bookings {
		//DeferPayInDays = 0
		//newDeferPayInDays = 0
		if booking.Status != repository.BookingStatusItineraryDraft &&
			booking.Status != repository.BookingStatusItineraryHold &&
			booking.Status != repository.BookingStatusItineraryTemplateDraft &&
			booking.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
			booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection &&
			booking.Status != repository.BookingStatusItineraryDeferred {
			continue
		}

		if !firstCheckIn.Valid || firstCheckIn.Time.After(booking.CheckIn) {
			firstCheckIn.Time = booking.CheckIn
			firstCheckIn.Valid = true
		}

		if !lastCheckIn.Valid || lastCheckIn.Time.Before(booking.CheckIn) {
			lastCheckIn.Time = booking.CheckIn
			lastCheckIn.Valid = true
		}

		hotel := m.HotelRepository.Get(booking.HotelId)
		hotelNames = append(hotelNames, hotel.Name)

		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryHold ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection ||
			booking.Status == repository.BookingStatusItineraryDeferred {
			allExpired = false
		}

		if booking.BookingDetails.CancellationDeadline != cancellationDeadline {

			if booking.BookingDetails.CancellationDeadline == "" {
				cancellationDeadline = ""
				itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, cancellationDeadline, "")
			} else {

				bnplDate, providerExt := deferred.ProduceBNPLCxlAndProviderExt(booking.BookingDetails.CancellationDeadline, booking.BookingDetails.ProviderPayByDate)

				if i == 0 {
					cancellationDeadline = booking.BookingDetails.CancellationDeadline
					itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, bnplDate, providerExt)
				} else {

					if cancellationDeadline != "" {
						currentDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
						DeferPayInDays := itineraryDeferPayInDays
						newDate, _ := time.Parse(utils.LayoutYYYYMMDD, booking.BookingDetails.CancellationDeadline)

						newDeferPayInDays := m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, bnplDate, providerExt)

						if currentDate.After(newDate) {
							cancellationDeadline = booking.BookingDetails.CancellationDeadline
						}

						if DeferPayInDays > newDeferPayInDays {
							itineraryDeferPayInDays = newDeferPayInDays
						}
					}
				}
			}
		}

		if booking.ProviderId == directsupplier.DirectSupplierProviderId {
			if !agency.SettingsDSNOPayment() {
				itineraryTotal += booking.Total
				depositTotal += booking.Total
			}
		} else {
			itineraryTotal += booking.Total
			depositTotal += booking.Total
		}
	}

	/*
		for i, booking := range itinerary.Bookings {
			//DeferPayInDays = 0
			//newDeferPayInDays = 0
			if booking.Status != repository.BookingStatusItineraryDraft &&
				booking.Status != repository.BookingStatusItineraryHold &&
				booking.Status != repository.BookingStatusItineraryTemplateDraft &&
				booking.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
				booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection &&
				booking.Status != repository.BookingStatusItineraryDeferred {
				continue
			}

			if !firstCheckIn.Valid || firstCheckIn.Time.After(booking.CheckIn) {
				firstCheckIn.Time = booking.CheckIn
				firstCheckIn.Valid = true
			}

			if !lastCheckIn.Valid || lastCheckIn.Time.Before(booking.CheckIn) {
				lastCheckIn.Time = booking.CheckIn
				lastCheckIn.Valid = true
			}

			hotel := m.HotelRepository.Get(booking.HotelId)
			hotelNames = append(hotelNames, hotel.Name)

			if booking.Status == repository.BookingStatusItineraryDraft ||
				booking.Status == repository.BookingStatusItineraryHold ||
				booking.Status == repository.BookingStatusItineraryTemplateDraft ||
				booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
				booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection ||
				booking.Status == repository.BookingStatusItineraryDeferred {
				allExpired = false
			}

			if booking.BookingDetails.ProviderPayByDate != cancellationDeadline || booking.BookingDetails.CancellationDeadline != cancellationDeadline {

				if booking.BookingDetails.ProviderPayByDate == "" {

					if booking.BookingDetails.CancellationDeadline == "" {
						cancellationDeadline = ""
						itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, cancellationDeadline, "")
					} else {

						if i == 0 {
							cancellationDeadline = booking.BookingDetails.CancellationDeadline
							itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, cancellationDeadline, "")
						} else {
							if cancellationDeadline != "" {
								currentDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
								DeferPayInDays := itineraryDeferPayInDays
								newDate, _ := time.Parse(utils.LayoutYYYYMMDD, booking.BookingDetails.CancellationDeadline)

								newDeferPayInDays := m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, booking.BookingDetails.CancellationDeadline, "")

								if currentDate.After(newDate) {
									cancellationDeadline = booking.BookingDetails.CancellationDeadline
								}

								if DeferPayInDays > newDeferPayInDays {
									itineraryDeferPayInDays = newDeferPayInDays
								}
							}
						}
					}
				} else {

					booking_providerPayByDate, _ := time.Parse(utils.LayoutYYYYMMDD, booking.BookingDetails.ProviderPayByDate)
					booking_cancellationDeadline, _ := time.Parse(utils.LayoutYYYYMMDD, booking.BookingDetails.CancellationDeadline)
					cancellationDeadlineForCalcPayByDate := booking.BookingDetails.CancellationDeadline
					providerExt := ""

					if cancellationDeadlineForCalcPayByDate != "" && booking_providerPayByDate.Before(booking_cancellationDeadline) {
						cancellationDeadlineForCalcPayByDate = booking.BookingDetails.ProviderPayByDate
						providerExt = "bnpl"
					}

					if cancellationDeadlineForCalcPayByDate == "" {

						cancellationDeadline = ""
						itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, cancellationDeadline, "")
					} else {

						if i == 0 {
							cancellationDeadline = booking.BookingDetails.CancellationDeadline
							itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, cancellationDeadline, providerExt)
						} else {
							if cancellationDeadline != "" {
								currentDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
								DeferPayInDays := itineraryDeferPayInDays
								newDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadlineForCalcPayByDate)

								newDeferPayInDays := m.UpdateBookingForPayByDate(deferRuleContext, booking, itinerary, cancellationDeadlineForCalcPayByDate, providerExt)

								if currentDate.After(newDate) {
									cancellationDeadline = cancellationDeadlineForCalcPayByDate
								}

								if DeferPayInDays > newDeferPayInDays {
									itineraryDeferPayInDays = newDeferPayInDays
								}
							}
						}
					}

				}

			}

			if booking.ProviderId == directsupplier.DirectSupplierProviderId {
				if !agency.SettingsDSNOPayment() {
					itineraryTotal += booking.Total
					depositTotal += booking.Total
				}
			} else {
				itineraryTotal += booking.Total
				depositTotal += booking.Total
			}
		}

	*/

	for i, transferBooking := range itinerary.TransferBookings {
		//DeferPayInDays = 0
		//newDeferPayInDays = 0
		if transferBooking.Status != repository.BookingStatusItineraryDraft &&
			transferBooking.Status != repository.BookingStatusItineraryHold &&
			transferBooking.Status != repository.BookingStatusItineraryTemplateDraft &&
			transferBooking.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
			transferBooking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection &&
			transferBooking.Status != repository.BookingStatusItineraryDeferred {
			continue
		}

		allExpired = false

		hotelNames = append(hotelNames, "transfer")

		if cancellationDeadline != "" || len(itinerary.Bookings) == 0 {

			if i == 0 && cancellationDeadline == "" {

				cancellationDeadline = m.TransferAction.GenerateCancelDeadline(transferBooking.PickupOneway).Format(utils.LayoutYYYYMMDD)

				itineraryDeferPayInDays = m.UpdateTransferBookingForPayByDate(deferRuleContext, transferBooking, itinerary, cancellationDeadline)

			} else {
				if cancellationDeadline == "" {
					//continue // not refundable
				} else {
					currentDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
					newDate := m.TransferAction.GenerateCancelDeadline(transferBooking.PickupOneway)
					newDateStr := newDate.Format(utils.LayoutYYYYMMDD)

					DeferPayInDays := itineraryDeferPayInDays

					newDeferPayInDays := m.UpdateTransferBookingForPayByDate(deferRuleContext, transferBooking, itinerary, newDateStr)

					if currentDate.After(newDate) {
						cancellationDeadline = newDate.Format(utils.LayoutYYYYMMDD)
					}

					if DeferPayInDays > newDeferPayInDays {
						itineraryDeferPayInDays = newDeferPayInDays
					}
				}

			}

		}

		if !firstCheckIn.Valid || firstCheckIn.Time.After(transferBooking.GetCheckIn()) {
			firstCheckIn.Time = transferBooking.GetCheckIn()
			firstCheckIn.Valid = true
		}

		if !lastCheckIn.Valid || lastCheckIn.Time.Before(transferBooking.GetCheckIn()) {
			lastCheckIn.Time = transferBooking.GetCheckIn()
			lastCheckIn.Valid = true
		}

		itineraryTotal += transferBooking.TotalPrice
		depositTotal += transferBooking.TotalPrice
	}

	for i, attractionBooking := range itinerary.AttractionBookings {

		//DeferPayInDays = 0
		//newDeferPayInDays = 0

		if attractionBooking.Status != repository.BookingStatusItineraryDraft &&
			attractionBooking.Status != repository.BookingStatusItineraryHold &&
			attractionBooking.Status != repository.BookingStatusItineraryTemplateDraft &&
			attractionBooking.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
			attractionBooking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection &&
			attractionBooking.Status != repository.BookingStatusItineraryDeferred {
			continue
		}

		attractionBookingDb, _ := model.NewAttractionBookingDbFromBooking(attractionBooking)

		allExpired = false

		hotelNames = append(hotelNames, "attraction")

		if cancellationDeadline != "" || (len(itinerary.Bookings) == 0 && len(itinerary.TransferBookings) == 0) {

			if i == 0 && cancellationDeadline == "" {

				cancellationDeadline = m.AttractionAction.GenerateCancelDeadline(attractionBookingDb)
				itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, attractionBooking, itinerary, cancellationDeadline, "")

			} else {

				if cancellationDeadline == "" {
					//continue // not refundable
				} else {

					currentDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
					DeferPayInDays := itineraryDeferPayInDays

					newDateStr := m.AttractionAction.GenerateCancelDeadline(attractionBookingDb)

					newDeferPayInDays := m.UpdateBookingForPayByDate(deferRuleContext, attractionBooking, itinerary, newDateStr, "")

					newDate, err := time.Parse(utils.LayoutYYYYMMDD, newDateStr)
					if err == nil && currentDate.After(newDate) {
						cancellationDeadline = newDate.Format(utils.LayoutYYYYMMDD)
					}

					if DeferPayInDays > newDeferPayInDays {
						itineraryDeferPayInDays = newDeferPayInDays
					}
				}
			}
		}

		if !firstCheckIn.Valid || firstCheckIn.Time.After(attractionBooking.CheckIn) {
			firstCheckIn.Time = attractionBooking.CheckIn
			firstCheckIn.Valid = true
		}

		if !lastCheckIn.Valid || lastCheckIn.Time.Before(attractionBooking.CheckOut) {
			lastCheckIn.Time = attractionBooking.CheckOut
			lastCheckIn.Valid = true
		}

		itineraryTotal += attractionBooking.Total
		depositTotal += attractionBooking.Total
	}

	for i, carrentalBooking := range itinerary.CarRentalBookings {

		//DeferPayInDays = 0
		//newDeferPayInDays = 0

		if carrentalBooking.Status != repository.BookingStatusItineraryDraft &&
			carrentalBooking.Status != repository.BookingStatusItineraryHold &&
			carrentalBooking.Status != repository.BookingStatusItineraryTemplateDraft &&
			carrentalBooking.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
			carrentalBooking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection &&
			carrentalBooking.Status != repository.BookingStatusItineraryDeferred {
			continue
		}

		carRentalBookingDb, _ := model.NewCarRentalBookingDbFromBooking(carrentalBooking)

		allExpired = false

		hotelNames = append(hotelNames, "carrental")

		if cancellationDeadline != "" || (len(itinerary.Bookings) == 0 && len(itinerary.TransferBookings) == 0 && len(itinerary.AttractionBookings) == 0) {
			if i == 0 && cancellationDeadline == "" {

				cancellationDeadline = m.CarRentalAction.GenerateCancelDeadline(carRentalBookingDb)

				itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, carrentalBooking, itinerary, cancellationDeadline, "")

			} else {

				if cancellationDeadline == "" {
					//continue // not refundable
				} else {

					currentDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
					/*deferRuleContext, DeferPayInDays = m.DeferRuleAction.GetDeferPayInDaysWithContextCxlDeadline(
					deferRuleContext,
					m.Context.Profile.Id, carrentalBooking.ProviderId, "", itinerary.AgencyId,
					cancellationDeadline)*/

					DeferPayInDays := itineraryDeferPayInDays

					newDateStr := m.CarRentalAction.GenerateCancelDeadline(carRentalBookingDb)

					newDeferPayInDays := m.UpdateBookingForPayByDate(deferRuleContext, carrentalBooking, itinerary, newDateStr, "")

					newDate, err := time.Parse(utils.LayoutYYYYMMDD, newDateStr)
					if err == nil && currentDate.After(newDate) {
						cancellationDeadline = newDate.Format(utils.LayoutYYYYMMDD)
					}

					if DeferPayInDays > newDeferPayInDays {
						itineraryDeferPayInDays = newDeferPayInDays
					}
				}
			}
		}

		if !firstCheckIn.Valid || firstCheckIn.Time.After(carrentalBooking.CheckIn) {
			firstCheckIn.Time = carrentalBooking.CheckIn
			firstCheckIn.Valid = true
		}

		if !lastCheckIn.Valid || lastCheckIn.Time.Before(carrentalBooking.CheckOut) {
			lastCheckIn.Time = carrentalBooking.CheckOut
			lastCheckIn.Valid = true
		}

		itineraryTotal += carrentalBooking.Total
		depositTotal += carrentalBooking.Total
	}

	for i, multitourBookings := range itinerary.MultiTourBookings {

		//DeferPayInDays = 0
		//newDeferPayInDays = 0

		if multitourBookings.Status != repository.BookingStatusItineraryDraft &&
			multitourBookings.Status != repository.BookingStatusItineraryHold &&
			multitourBookings.Status != repository.BookingStatusItineraryTemplateDraft &&
			multitourBookings.Status != repository.BookingStatusItineraryCustomerSelectedDates &&
			multitourBookings.Status != repository.BookingStatusItineraryCustomerSubmitedSelection &&
			multitourBookings.Status != repository.BookingStatusItineraryDeferred {
			continue
		}

		multitourBookingDb, _ := model.NewMultiTourBookingDbFromBooking(multitourBookings)

		allExpired = false

		hotelNames = append(hotelNames, "multitour")

		if cancellationDeadline != "" || (len(itinerary.Bookings) == 0 && len(itinerary.TransferBookings) == 0 && len(itinerary.AttractionBookings) == 0 && len(itinerary.CarRentalBookings) == 0) {
			if i == 0 && cancellationDeadline == "" {

				cancellationDeadline = m.MultiTourAction.GenerateCancelDeadline(multitourBookingDb)

				itineraryDeferPayInDays = m.UpdateBookingForPayByDate(deferRuleContext, multitourBookings, itinerary, cancellationDeadline, "")

			} else {

				if cancellationDeadline == "" {
					continue // not refundable
				}

				currentDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
				DeferPayInDays := itineraryDeferPayInDays

				newDateStr := m.MultiTourAction.GenerateCancelDeadline(multitourBookingDb)

				newDeferPayInDays := m.UpdateBookingForPayByDate(deferRuleContext, multitourBookings, itinerary, newDateStr, "")

				newDate, err := time.Parse(utils.LayoutYYYYMMDD, newDateStr)
				if err == nil && currentDate.After(newDate) {
					cancellationDeadline = newDate.Format(utils.LayoutYYYYMMDD)
				}

				if DeferPayInDays > newDeferPayInDays {
					itineraryDeferPayInDays = newDeferPayInDays
				}
			}
		}

		if !firstCheckIn.Valid || firstCheckIn.Time.After(multitourBookings.CheckIn) {
			firstCheckIn.Time = multitourBookings.CheckIn
			firstCheckIn.Valid = true
		}

		if !lastCheckIn.Valid || lastCheckIn.Time.Before(multitourBookings.CheckOut) {
			lastCheckIn.Time = multitourBookings.CheckOut
			lastCheckIn.Valid = true
		}

		itineraryTotal += multitourBookings.Total
		depositTotal += multitourBookings.Total
	}

	itinerary.FirstCheckIn = firstCheckIn
	itinerary.LastCheckIn = lastCheckIn
	itinerary.NumHotels = len(itinerary.Bookings)
	itinerary.TotalChargeAmount = itineraryTotal
	itinerary.DepositTotal = depositTotal
	itinerary.DepositRequired = false
	itinerary.CancellationDeadline = func() utils.NullTime {

		if cancellationDeadline == "" {
			return utils.NullTime{}
		}

		date := utils.NullTime{}
		date.Valid = true
		date.Time, _ = time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)

		return date
	}()

	payByDate := utils.GetLocalProfileTime(itinerary.ProfileId, time.Now().UTC()).AddDate(0, 0, itineraryDeferPayInDays)
	itinerary.PayByDate = func() utils.NullTime {
		if itineraryDeferPayInDays == 0 {
			return utils.NullTime{}
		}
		date := utils.NullTime{}
		date.Valid = true
		date.Time = payByDate
		return date
	}()
	hotelNamesJson, _ := json.Marshal(hotelNames)
	itinerary.HotelNames = string(hotelNamesJson)

	if allExpired {
		itinerary.Status = repository.ItineraryStatusExpired
	}

	//fmt.Printf("@@@@@@@  Itinerary Recalculation : %v \n",  *itinerary)
	m.BookingItineraryRepository.Save(itinerary)

	return itinerary
}
