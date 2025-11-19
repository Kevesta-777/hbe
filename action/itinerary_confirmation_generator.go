package action

import (
	"encoding/json"
	"fmt"
	"roomres/action/deferred"
	"roomres/action/hotelprovidercontent"
	"roomres/model"
	"roomres/repository"
	utils "roomres/utils"
	"sort"
	"strings"
	"time"
)

func (m *ItineraryAction) GenerateItineraryConfirmation(payLater, hold, createHold bool, itinerary *repository.Itinerary) *model.ItineraryConfirmation {

	itineraryConfirmation := &model.ItineraryConfirmation{
		Id:            itinerary.Id,
		ItineraryCode: itinerary.Code,
		Bookings:      []*model.BookingConfirmation{},
		SystemStatus:  itinerary.Status,
	}

	if itinerary.Status == repository.ItineraryStatusConfirmed {
		itineraryConfirmation.Status = "Confirmed"
	} else if itinerary.Status == repository.ItineraryStatusHold || itinerary.Status == repository.ItineraryStatusDeferred {
		itineraryConfirmation.Status = "Confirmed"
	} else if itinerary.Status == repository.ItineraryStatusDepositTaken {
		itineraryConfirmation.Status = "Confirmed"
	} else {

		itineraryConfirmation.Status = "Pending"

		if hold {
			// single booking create hold from booking page
			if createHold {

				if payLater {
					itineraryConfirmation.ErrorMessage = "Unfortunately we have been unable to confirm this booking. Please try again or call us and we’ll help you out."
				} else {
					itineraryConfirmation.ErrorMessage = "Unfortunately we have been unable to hold this booking. Please try again or call us and we’ll help you out."
				}

			} else {

				if payLater {
					itineraryConfirmation.ErrorMessage = "We are just confirming this itinerary with suppliers. We will come back to you inside 2 hours. Please don't try to make the bookings again - we are on it!"
				} else {
					itineraryConfirmation.ErrorMessage = "Thanks for your request to place this itinerary on Hold. We are just confirming the reservation with our suppliers. We will come back to you inside 2 hours to update you."
				}
			}

		} else {
			itineraryConfirmation.ErrorMessage = "We are just confirming this itinerary with suppliers. We will come back to you inside 2 hours. Please don't try to make the bookings again - we are on it!"
		}

		return itineraryConfirmation
	}

	agency := m.AgencyRepository.Get(itinerary.AgencyId)

	//default
	itineraryConfirmation.IsAu = true
	itineraryConfirmation.DeferPaymentDate = deferred.DeferPaymentDate(itinerary.CancellationDeadline, agency.DeferDays)
	itineraryConfirmation.PayByDate = itinerary.PayByDate.Time.Format(utils.LayoutDD_Month_YYYY)
	itineraryConfirmation.AgencyName = agency.Name
	itineraryConfirmation.RequestedPaymentMethod = itinerary.RequestedPaymentMethod
	itineraryConfirmation.ProfileId = itinerary.ProfileId

	for i, booking := range itinerary.Bookings {

		if i == 0 {
			itineraryConfirmation.CompanyInfo = m.EmailAction.GenerateCompanyInfo(booking.ProfileId, booking.AffiliateProfileId)
			itineraryConfirmation.IsAu = booking.ProfileId == 1
		}

		//hotel := m.HotelRepository.GetFullInfo(booking.HotelId)
		hotel := m.HotelProviderContentAction.GetFullInfo(booking.HotelId)
		provider := m.ProviderRepository.Get(booking.ProviderId)

		isAu := repository.IsAu(provider, hotel)             ///  provider.IsAuGst() && hotel.Country != "AU"
		isAuNonGst := repository.IsAuNonGst(provider, hotel) ///booking.ProviderId != 1 && booking.ProviderId != 5 && (!provider.IsAuGst() || hotel.Country != "AU")

		itineraryBooking := &model.BookingConfirmation{}

		itineraryBooking.Status = "Confirmed"
		itineraryBooking.ProductTypeId = repository.ProductTypeIdHotel
		itineraryBooking.IsAu = isAu
		itineraryBooking.AgentBookingFee = booking.AgentBookingFee
		itineraryBooking.IsAuNonGst = isAuNonGst
		itineraryBooking.BookingId = booking.BookingId
		itineraryBooking.CheckInDate = booking.CheckIn
		itineraryBooking.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.CheckOut = booking.CheckOut.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.HotelName = hotel.Name
		itineraryBooking.HotelAddress = hotel.Address()
		itineraryBooking.ProviderId = booking.ProviderId
		itineraryBooking.CommissionPayout = booking.CommissionPayout
		itineraryBooking.Total = booking.Total
		itineraryBooking.PointsEarned = booking.PointsEarned
		itineraryBooking.PaidByPoints = booking.PaidByPoints
		itineraryBooking.RoomName = booking.RoomType
		itineraryBooking.PaymentType = booking.PaymentType
		itineraryBooking.FullName = booking.CustomerName
		itineraryBooking.BookingGroupCode = booking.BookingGroupCode
		itineraryBooking.SpecialRequest = booking.SpecialRequest
		itineraryBooking.BookingRef = booking.VoucherBookingRef() //booking.ProviderBookingRef
		itineraryBooking.CancelPolicies = booking.BookingDetails.CancelPolicies
		itineraryBooking.FreeCancellation = booking.BookingDetails.FreeCancellation
		itineraryBooking.NonRefundable = booking.BookingDetails.RoomNRF
		itineraryBooking.IsOnCredit = booking.IsOnCredit()

		itineraryBooking.PricePerNightAllRooms = booking.GetPricePerNight()
		itineraryBooking.Nights = booking.GetLos()
		itineraryBooking.ProfileCurrency = m.Context.Profiles[booking.ProfileId].GetVariableValueOrEmpty(repository.ProfileCurrencyEnum)

		itineraryBooking.Rooms = booking.BookingDetails.Rooms
		itineraryBooking.Surcharges = booking.BookingDetails.Surcharges
		itineraryBooking.HotelFees = booking.BookingDetails.HotelFees

		itineraryBooking.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(booking)
		itineraryBooking.DisplayGstMessage, itineraryBooking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

		if booking.ProviderId == hotelprovidercontent.ProviderIdHotelCollect {

			itineraryBooking.PayAtHotel = true
			itineraryBooking.BillableCurrency = booking.BookingDetails.BillableCurrency

			itineraryBooking.BillablePriceMessage = utils.BillablePriceMessage(
				repository.GetProfileCurrencyCode(booking.ProfileId), booking.BookingDetails.BillableCurrency)

			if len(booking.BookingDetails.DepositPolicies) > 0 {
				itineraryBooking.BillablePayNow = booking.BookingDetails.DepositPolicies[0].Amount
				itineraryBooking.BillablePayAtProperty = booking.BookingDetails.BillableTotal - booking.BookingDetails.DepositPolicies[0].Amount
			} else {
				itineraryBooking.BillablePayAtProperty = booking.BookingDetails.BillableTotal
			}
		}

		itineraryConfirmation.Bookings = append(itineraryConfirmation.Bookings, itineraryBooking)
	}

	for i, transferBooking := range itinerary.TransferBookings {

		if i == 0 {
			itineraryConfirmation.CompanyInfo = m.EmailAction.GenerateCompanyInfo(transferBooking.ProfileId, transferBooking.AffiliateProfileId)
			itineraryConfirmation.IsAu = transferBooking.ProfileId == 1
		}

		itineraryTransferBooking := &model.TransferConfirmation{}

		isAu := true
		isAuNonGst := true

		itineraryTransferBooking.Status = "Confirmed"
		itineraryTransferBooking.ProductTypeId = repository.ProductTypeIdTransfer
		itineraryTransferBooking.IsAu = isAu
		itineraryTransferBooking.IsAuNonGst = isAuNonGst
		itineraryTransferBooking.AgentBookingFee = transferBooking.AgentBookingFee
		itineraryTransferBooking.TransferBookingId = transferBooking.Id
		itineraryTransferBooking.CancelPolicy = m.TransferBookingRepository.GenerateCancellationPolicyText(transferBooking.PickupOneway)
		details := &model.TransferDetails{}
		err := json.Unmarshal([]byte(transferBooking.DetailsJson), &details)
		if err != nil {
			fmt.Println("Unmarshal Error!")
		}
		Transfers := details.BookingRequest.Request.Transfers
		for _, transfer := range Transfers {
			fmt.Println("Transfers=====>", transfer)
		}

		itineraryTransferBooking.PickupDate = transferBooking.PickupOneway

		if Transfers[0].FromDetails.Flight != nil {
			itineraryTransferBooking.PickUpTime = Transfers[0].FromDetails.Flight.ArrivalDateTime
		}
		if Transfers[0].FromDetails.Accommodation != nil {
			itineraryTransferBooking.PickUpTime = Transfers[0].FromDetails.Accommodation.PickupDateTime
		}
		if Transfers[0].FromDetails.Cruise != nil {
			itineraryTransferBooking.PickUpTime = Transfers[0].FromDetails.Cruise.ArrivalDateTime
		}

		if Transfers[0].ToDetails.Flight != nil {
			itineraryTransferBooking.TransferTime = Transfers[0].ToDetails.Flight.DepartureDateTime
		}
		if Transfers[0].ToDetails.Accommodation != nil {
			itineraryTransferBooking.TransferTime = Transfers[0].ToDetails.Accommodation.PickupDateTime
		}
		if Transfers[0].ToDetails.Cruise != nil {
			itineraryTransferBooking.TransferTime = Transfers[0].ToDetails.Cruise.DepartureDateTime
		}
		itineraryTransferBooking.PickUpLocation = Transfers[0].FromDetails.GetName()
		itineraryTransferBooking.DropOffLocation = Transfers[0].ToDetails.GetName()
		itineraryTransferBooking.Total = transferBooking.TotalPrice
		itineraryTransferBooking.ProfileCurrency = transferBooking.Currency

		itineraryTransferBooking.PointsEarned = transferBooking.PointsEarned
		itineraryTransferBooking.PaidByPoints = transferBooking.PaidByPoints

		itineraryTransferBooking.CustomerName = transferBooking.Firstname + " " + transferBooking.Lastname
		itineraryTransferBooking.CustomerEmail = transferBooking.Email
		itineraryTransferBooking.CustomerPhoneNumber = transferBooking.Telephone
		itineraryTransferBooking.Passengers = Transfers[0].NoAdults + Transfers[0].NoChildren + Transfers[0].NoInfants
		itineraryTransferBooking.ProductType = Transfers[0].ProductType

		itineraryTransferBooking.DisplayGstMessage, itineraryTransferBooking.GstMessage = m.GstAction.GenerateGstMessage(transferBooking.GstType, transferBooking.GstValue, transferBooking.ProfileId)

		itineraryConfirmation.Transfers = append(itineraryConfirmation.Transfers, itineraryTransferBooking)
	}

	for i, booking := range itinerary.AttractionBookings {

		if i == 0 {
			itineraryConfirmation.CompanyInfo = m.EmailAction.GenerateCompanyInfo(booking.ProfileId, booking.AffiliateProfileId)
			itineraryConfirmation.IsAu = booking.ProfileId == 1
		}

		isAu := true
		isAuNonGst := true

		attractionBookingDb, err := model.NewAttractionBookingDbFromBooking(booking)

		if err != nil {

			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("GenerateItineraryConfirmation Error %v", *booking),
				fmt.Sprintf("%s", err),
			)
		}

		itineraryBooking := &model.AttractionConfirmation{}

		itineraryBooking.Status = "Confirmed"
		itineraryBooking.ProductTypeId = repository.ProductTypeIdAttraction
		itineraryBooking.IsAu = isAu
		itineraryBooking.AgentBookingFee = booking.AgentBookingFee
		itineraryBooking.IsAuNonGst = isAuNonGst
		itineraryBooking.BookingId = booking.BookingId
		itineraryBooking.CheckInDate = booking.CheckIn
		itineraryBooking.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.CheckOut = booking.CheckOut.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.ProviderId = booking.ProviderId
		itineraryBooking.CommissionPayout = booking.CommissionPayout
		itineraryBooking.Total = booking.Total
		itineraryBooking.PointsEarned = booking.PointsEarned
		itineraryBooking.PaidByPoints = booking.PaidByPoints
		itineraryBooking.PaymentType = booking.PaymentType
		itineraryBooking.FullName = booking.CustomerName
		itineraryBooking.BookingGroupCode = booking.BookingGroupCode
		itineraryBooking.SpecialRequest = booking.SpecialRequest
		itineraryBooking.BookingRef = booking.ProviderBookingRef
		itineraryBooking.CancelPolicies = attractionBookingDb.Details.GetCancelPolicies()
		itineraryBooking.FreeCancellation = ""
		itineraryBooking.NonRefundable = false

		itineraryBooking.Nights = booking.GetLos()
		itineraryBooking.ProfileCurrency = m.ProfileAction.GetProfileCurrencyCode(booking.ProfileId)

		itineraryBooking.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(booking)

		itineraryBooking.DisplayGstMessage, itineraryBooking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

		itineraryBooking.AttractionName = attractionBookingDb.Details.GetName()
		itineraryBooking.AttractionModalityName = attractionBookingDb.Details.GetModalityName()
		itineraryBooking.AttractionAddress = attractionBookingDb.Details.GetAddress()
		itineraryBooking.Comments = attractionBookingDb.Details.GetBookingComments()
		itineraryBooking.PaxDistribution = attractionBookingDb.Details.GetPaxInfo()
		itineraryBooking.Questions = attractionBookingDb.Details.GetQuestions()
		itineraryBooking.Phone = attractionBookingDb.Details.GetPhone()

		itineraryConfirmation.Attractions = append(itineraryConfirmation.Attractions, itineraryBooking)
	}

	for i, booking := range itinerary.CarRentalBookings {

		if i == 0 {
			itineraryConfirmation.CompanyInfo = m.EmailAction.GenerateCompanyInfo(booking.ProfileId, booking.AffiliateProfileId)
			itineraryConfirmation.IsAu = booking.ProfileId == 1
		}

		isAu := true
		isAuNonGst := true

		carrentalBookingDb, err := model.NewCarRentalBookingDbFromBooking(booking)

		if err != nil {

			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("GenerateItineraryConfirmation Error %v", *booking),
				fmt.Sprintf("%s", err),
			)
		}

		itineraryBooking := &model.CarRentalConfirmation{}

		itineraryBooking.Status = "Confirmed"
		itineraryBooking.ProductTypeId = repository.ProductTypeIdCarRental
		itineraryBooking.IsAu = isAu
		itineraryBooking.AgentBookingFee = booking.AgentBookingFee
		itineraryBooking.IsAuNonGst = isAuNonGst
		itineraryBooking.BookingId = booking.BookingId
		itineraryBooking.CheckInDate = booking.CheckIn
		itineraryBooking.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.CheckOut = booking.CheckOut.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.ProviderId = booking.ProviderId
		itineraryBooking.CommissionPayout = booking.CommissionPayout
		itineraryBooking.Total = booking.Total
		itineraryBooking.Email = carrentalBookingDb.Details.BookingRequest.Email
		itineraryBooking.Phone = carrentalBookingDb.Details.BookingRequest.Phone
		itineraryBooking.PointsEarned = booking.PointsEarned
		itineraryBooking.PaidByPoints = booking.PaidByPoints
		itineraryBooking.PaymentType = booking.PaymentType
		itineraryBooking.FullName = booking.CustomerName
		itineraryBooking.BookingGroupCode = booking.BookingGroupCode
		itineraryBooking.SpecialRequest = booking.SpecialRequest
		itineraryBooking.BookingRef = booking.ProviderBookingRef
		itineraryBooking.CancelPolicies = carrentalBookingDb.Details.CancellationPolicyText
		itineraryBooking.FreeCancellation = ""
		itineraryBooking.NonRefundable = false

		itineraryBooking.Nights = booking.GetLos()
		itineraryBooking.ProfileCurrency = carrentalBookingDb.Details.RateDetail.TotalCharge.CurrencyCode

		itineraryBooking.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(booking)

		itineraryBooking.DisplayGstMessage, itineraryBooking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

		if carrentalBookingDb.Details != nil && carrentalBookingDb.Details.RateDetail != nil {
			vehicle := carrentalBookingDb.Details.RateDetail.Vehicle
			vehRentalCore := carrentalBookingDb.Details.RateDetail.VehRentalCore
			LocationDetails := carrentalBookingDb.Details.RateDetail.LocationDetails

			itineraryBooking.VehicleName = vehicle.VehMakeModel.Name
			itineraryBooking.VehicleCode = vehicle.VehMakeModel.Code
			itineraryBooking.PickupTime = utils.ConvertStringToTimeWithFormat(vehRentalCore.PickUpDateTime, utils.LayoutUTC).Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			itineraryBooking.DropoffTime = utils.ConvertStringToTimeWithFormat(vehRentalCore.ReturnDateTime, utils.LayoutUTC).Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			fromLocations := []string{}
			toLocations := []string{}

			if LocationDetails[0].Address.StreetNmbr != "" {
				fromLocations = append(fromLocations, LocationDetails[0].Address.StreetNmbr)
			}
			if LocationDetails[0].Address.AddressLine != "" {
				fromLocations = append(fromLocations, LocationDetails[0].Address.AddressLine)
			}
			if LocationDetails[0].Address.CityName != "" {
				fromLocations = append(fromLocations, LocationDetails[0].Address.CityName)
			}
			if LocationDetails[0].Address.PostalCode != "" {
				fromLocations = append(fromLocations, LocationDetails[0].Address.PostalCode)
			}
			if LocationDetails[0].Address.StateProv != nil && LocationDetails[0].Address.StateProv.StateCode != "" {
				fromLocations = append(fromLocations, LocationDetails[0].Address.StateProv.StateCode)
			}
			if LocationDetails[0].Address.CountryName != "" {
				fromLocations = append(fromLocations, LocationDetails[0].Address.CountryName)
			}

			if LocationDetails[1].Address.StreetNmbr != "" {
				toLocations = append(toLocations, LocationDetails[1].Address.StreetNmbr)
			}
			if LocationDetails[1].Address.AddressLine != "" {
				toLocations = append(toLocations, LocationDetails[1].Address.AddressLine)
			}
			if LocationDetails[1].Address.CityName != "" {
				toLocations = append(toLocations, LocationDetails[1].Address.CityName)
			}
			if LocationDetails[1].Address.PostalCode != "" {
				toLocations = append(toLocations, LocationDetails[1].Address.PostalCode)
			}
			if LocationDetails[1].Address.StateProv != nil && LocationDetails[1].Address.StateProv.StateCode != "" {
				toLocations = append(toLocations, LocationDetails[1].Address.StateProv.StateCode)
			}
			if LocationDetails[1].Address.CountryName != "" {
				toLocations = append(toLocations, LocationDetails[1].Address.CountryName)
			}

			itineraryBooking.ToLocation = strings.Join(toLocations, ", ")
			itineraryBooking.FromLocation = strings.Join(fromLocations, ", ")
		}

		itineraryBooking.IsHertz = carrentalBookingDb.Details.IsHertz()
		itineraryBooking.IsAvis = carrentalBookingDb.Details.IsAvis()
		itineraryBooking.IsKeyInGo = carrentalBookingDb.Details.IsKeyInGo()
		itineraryBooking.RentalDays = carrentalBookingDb.Details.GetRentalDays()
		itineraryBooking.AccountingInformation = carrentalBookingDb.Details.GetAccountingInformation()
		itineraryBooking.IATA = carrentalBookingDb.Details.GetIATA()
		itineraryBooking.RateCode = carrentalBookingDb.Details.GetRateCode()
		itineraryBooking.PreRegistrationUrl = carrentalBookingDb.Details.GetPreRegistrationUrl()
		itineraryBooking.RateDetail = carrentalBookingDb.Details.RateDetail
		itineraryBooking.BookingRequest = carrentalBookingDb.Details.BookingRequest

		itineraryConfirmation.CarRentals = append(itineraryConfirmation.CarRentals, itineraryBooking)
	}

	for i, booking := range itinerary.MultiTourBookings {

		if i == 0 {
			itineraryConfirmation.CompanyInfo = m.EmailAction.GenerateCompanyInfo(booking.ProfileId, booking.AffiliateProfileId)
			itineraryConfirmation.IsAu = booking.ProfileId == 1
		}

		isAu := true
		isAuNonGst := true

		multitourBookingDb, err := model.NewMultiTourBookingDbFromBooking(booking)

		if err != nil {

			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("GenerateItineraryConfirmation Error %v", *booking),
				fmt.Sprintf("%s", err),
			)
		}

		itineraryBooking := &model.MultiTourConfirmation{}

		itineraryBooking.ProductTypeId = repository.ProductTypeIdMultiTour
		itineraryBooking.IsAu = isAu
		itineraryBooking.AgentBookingFee = booking.AgentBookingFee
		itineraryBooking.IsAuNonGst = isAuNonGst
		itineraryBooking.BookingId = booking.BookingId
		itineraryBooking.CheckInDate = booking.CheckIn
		itineraryBooking.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.CheckOut = booking.CheckOut.Format(utils.LayoutYYYYMMDD)
		itineraryBooking.ProviderId = booking.ProviderId
		itineraryBooking.CommissionPayout = booking.CommissionPayout
		itineraryBooking.Total = booking.Total
		// itineraryBooking.DepositTotal = booking.DepositTotal
		if itinerary.Status == repository.ItineraryStatusDepositTaken {
			itineraryBooking.Status = "Deposit Taken"
			multitourDetails := multitourBookingDb.Details
			if multitourDetails.ActivityDetail == nil || multitourDetails.ActivityDetail.CancellationPolicy == nil ||
				len(multitourDetails.ActivityDetail.CancellationPolicy.PenaltyRules) == 0 {
				cxlDeadline := utils.GetCurrentLocalCompanyTime().AddDate(0, 0, 1)
				itineraryBooking.CancelDeadLine = cxlDeadline.Format(utils.LayoutDD_MMM_YYYY_HH_MM)
			} else {
				var cxlDeadline time.Time

				penaltyRules := multitourDetails.ActivityDetail.CancellationPolicy.PenaltyRules

				sort.Slice(penaltyRules, func(i, j int) bool {
					return penaltyRules[i].CutoffHours < penaltyRules[j].CutoffHours
				})

				hours := penaltyRules[0].CutoffHours

				cxlDeadline, _ = time.Parse(utils.LayoutYYYYMMDD, multitourDetails.BookingRequest.From)
				cxlDeadline = cxlDeadline.Add(-time.Hour * time.Duration(hours))
				cxlDeadline = cxlDeadline.AddDate(0, 0, -29)

				if cxlDeadline.Before(utils.GetCurrentLocalCompanyTime()) {
					cxlDeadline = utils.GetCurrentLocalCompanyTime().AddDate(0, 0, 1)
				}

				itineraryBooking.CancelDeadLine = cxlDeadline.Format(utils.LayoutDD_MMM_YYYY_HH_MM)
			}
		} else {
			itineraryBooking.Status = "Confirmed"
		}
		itineraryBooking.PointsEarned = booking.PointsEarned
		itineraryBooking.PaidByPoints = booking.PaidByPoints
		itineraryBooking.PaymentType = booking.PaymentType
		itineraryBooking.FullName = booking.CustomerName
		itineraryBooking.BookingGroupCode = booking.BookingGroupCode
		itineraryBooking.SpecialRequest = booking.SpecialRequest
		itineraryBooking.BookingRef = booking.ProviderBookingRef
		itineraryBooking.CancelPolicies = multitourBookingDb.Details.GetCancelPolicies()
		itineraryBooking.FreeCancellation = ""
		itineraryBooking.NonRefundable = false

		itineraryBooking.Nights = booking.GetLos()
		itineraryBooking.ProfileCurrency = m.ProfileAction.GetProfileCurrencyCode(booking.ProfileId)

		itineraryBooking.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(booking)

		itineraryBooking.DisplayGstMessage, itineraryBooking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

		itineraryBooking.ActivityName = multitourBookingDb.Details.GetNameBasic()
		itineraryBooking.PaxDistribution = multitourBookingDb.Details.GetPaxInfo()
		// itineraryBooking.Phone = multitourBookingDb.Details.BookingRequest.CheckoutRequest

		itineraryConfirmation.MultiTours = append(itineraryConfirmation.MultiTours, itineraryBooking)
	}

	itineraryConfirmation.SortBookings()

	return itineraryConfirmation
}
