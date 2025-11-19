package action

import (
	"encoding/json"
	"fmt"
	"roomres/attraction"
	carhire "roomres/carrental"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/carrental"
	"roomres/repository"
	"roomres/utils"

	uuid "github.com/satori/go.uuid"
)

func (m *ItineraryAction) GetBookingInfo(booking *repository.Booking) *models.BookingInfoResponse {

	bookingInfoRequest := &models.BookingInfoRequest{}

	bookingInfoRequest.InternalBookingId = booking.BookingId
	bookingInfoRequest.CancelledAt = booking.CancelledAt

	bookingInfoRequest.BookingId = booking.ProviderBookingRef
	bookingInfoRequest.ProviderId = booking.ProviderId
	bookingInfoRequest.AgencyId = booking.AgencyId
	bookingInfoRequest.HotelId = booking.HotelId
	bookingInfoRequest.SupplierRef = booking.SupplierRef
	bookingInfoRequest.BookingEmail = "bookings@room-res.com" //"support@room-res.com" //"bookings@room-res.com"
	bookingInfoRequest.CurrencyCode = m.Context.Profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum)

	guid := uuid.Must(uuid.NewV4())
	bookingInfoRequest.SessionId = fmt.Sprintf("%s", guid)
	if m.Context.Request != nil {
		bookingInfoRequest.IpAddress = m.Context.Request.Header.Get("X-Forwarded-For")
		bookingInfoRequest.UserAgent = m.Context.Request.Header.Get("User-Agent")
	}

	// fmt.Println("bookingInfoRequest", bookingInfoRequest, booking.ProviderId)

	if booking.ProviderId == 16 {
		bookingInfoResponse, err := m.HolidayTaxClient.GetBooking(booking.ProviderBookingRef)
		if err != nil || bookingInfoResponse.Error != nil {
			return &models.BookingInfoResponse{}
		} else {
			detail, _ := json.Marshal(bookingInfoResponse.Booking)

			bookingInfo := &models.BookingInfoResponse{
				BookingId: bookingInfoResponse.Booking.General.BookingReference,
				Detail:    string(detail),
			}

			if bookingInfoResponse.Booking.Pricing != nil {

				bookingInfo.TotalAmount = utils.ConvertStringToFloat32(bookingInfoResponse.Booking.Pricing.TotalPrice) +
					utils.ConvertStringToFloat32(bookingInfoResponse.Booking.Pricing.CreditAmount)
			}

			if len(bookingInfoResponse.Booking.Transfers) > 0 {

				bookingInfo.Status = bookingInfoResponse.Booking.Transfers[0].TransferStatus

				if bookingInfoResponse.Booking.General != nil {
					bookingInfo.Status = fmt.Sprintf("%s (%d)", bookingInfo.Status, bookingInfoResponse.Booking.General.BookingStatusId)
				}
			}

			return bookingInfo
		}
	} else if booking.ProviderId == 24 { //multitour
		bookingInfoResponse := m.MultiTourAction.GetBookingStatus(booking.ProviderBookingRef)
		if bookingInfoResponse.Error != nil {
			return &models.BookingInfoResponse{}
		} else {
			detail, _ := json.Marshal(bookingInfoResponse.Result)

			bookingInfo := &models.BookingInfoResponse{
				BookingId: booking.ProviderBookingRef,
				Detail:    string(detail),
			}

			bookingInfo.TotalAmount = bookingInfoResponse.Result.TotalPaid
			bookingInfo.Status = bookingInfoResponse.Result.Status

			return bookingInfo
		}
	} else if booking.ProviderId == 20 { //attraction

		profileVariable := m.ProfileRepository.GetVariable(booking.ProfileId, repository.AttractionSettingsEnum)
		attractionClient := attraction.NewAttractionBookingProviderByDbProfile(profileVariable.Value, m.Context.Log)

		bookingInfoResponse := attractionClient.GetBooking(booking.ProviderBookingRef)
		if bookingInfoResponse.Errors != nil || bookingInfoResponse.Booking == nil {
			return &models.BookingInfoResponse{}
		} else {
			detail, _ := json.Marshal(bookingInfoResponse.Booking)

			bookingInfo := &models.BookingInfoResponse{
				BookingId:   booking.ProviderBookingRef,
				Detail:      string(detail),
				Status:      bookingInfoResponse.Booking.Status,
				TotalAmount: bookingInfoResponse.Booking.Total,
			}

			return bookingInfo
		}
	} else if booking.ProviderId == 22 { //carhire
		bookingInfo := &models.BookingInfoResponse{}

		carrentalBookingDb, _ := model.NewCarRentalBookingDbFromBooking(booking)

		retrieveRequest := &carrental.CarRentalRetrieveReservationRequest{
			EchoToken: "1.0",
			Version:   "1.0",
			Xmlns:     "http://www.opentravel.org/OTA/2003/05",
			VehRetResRQCore: &carrental.VehRetResRQCore{
				UniqueID: &carrental.UniqueID{
					ID_Context: booking.ProviderBookingRef, // "CN564511248750",
				},
				PersonName: &carrental.PersonName{
					Surname: carrentalBookingDb.Details.BookingRequest.Lastname,
				},
			},
		}

		profileVariable := m.ProfileRepository.GetVariable(booking.ProfileId, repository.CarRentalSettingsEnum)
		CarRentalClient := carhire.NewCarRentalBookingProviderByDbProfile(profileVariable.Value, m.Context.Log)

		result := CarRentalClient.RetrieveReservation(retrieveRequest)
		if result.SoapBody != nil && result.SoapBody.VehRetResRSCore != nil {
			vehReservation := result.SoapBody.VehRetResRSCore.VehReservation
			vehRetResRSInfo := result.SoapBody.VehRetResRSInfo
			core := vehReservation.VehSegmentCore
			if len(core.ConfIDs) > 0 {
				bookingInfo.BookingId = core.ConfIDs[0].ID_Context
				bookingInfo.Status = vehReservation.ReservationStatus
				bookingInfo.TotalAmount = vehReservation.VehSegmentCore.TotalCharge.EstimatedTotalAmount
				bookingInfo.BookNowPayLaterDate = result.SoapBody.TimeStamp
				bookingInfo.Contact = &models.Guest{
					FirstName:         vehReservation.Customer.Primary.PersonName.GivenName,
					LastName:          vehReservation.Customer.Primary.PersonName.Surname,
					Email:             vehReservation.Customer.Primary.Email,
					Phone:             vehReservation.Customer.Primary.Telephone.PhoneNumber,
					Address:           vehReservation.Customer.Primary.Address.StreetNmbr + vehReservation.Customer.Primary.Address.CityName,
					CountryOfPassport: vehReservation.Customer.Primary.CitizenCountryName.Code,
				}
				bookingInfo.VehRetResponse = &models.VehRetResponse{
					Vendor:               vehReservation.VehSegmentCore.Vendor.Value,
					VendorCompanyName:    vehReservation.VehSegmentCore.Vendor.CompanyShortName,
					BookingStatus:        vehReservation.ReservationStatus,
					ProductInformation:   vehRetResRSInfo.TPA_Extensions.ProductInformation.Url,
					VendorTravelSelector: vehReservation.VehSegmentCore.Vendor.TravelSector,
					PickupTime:           vehReservation.VehSegmentCore.VehRentalCore.PickUpDateTime,
					ReturnTime:           vehReservation.VehSegmentCore.VehRentalCore.ReturnDateTime,
					PickupLocation:       vehReservation.VehSegmentCore.VehRentalCore.PickUpLocation.Value,
					ReturnLocation:       vehReservation.VehSegmentCore.VehRentalCore.ReturnLocation.Value,
					VehicleModel:         vehReservation.VehSegmentCore.Vehicle.VehMakeModel.Name,
					VehiclePicture:       vehReservation.VehSegmentCore.Vehicle.PictureURL,
					TotalChargeCurrency:  vehReservation.VehSegmentCore.TotalCharge.CurrencyCode,
					TotalChargeAmount:    vehReservation.VehSegmentCore.TotalCharge.EstimatedTotalAmount,
					PaymentRule:          vehReservation.VehSegmentInfo.PaymentRules.PaymentRule[0].Value,
				}
				for _, corId := range core.ConfIDs {
					if len(corId.ID) > 0 {
						bookingInfo.VehRetResponse.RoomresID = corId.ID
						break
					}
				}
			}
		} else {
			fmt.Printf("bookingInfoResponse NULL \n")
		}
		return bookingInfo
	} else {
		bookingInfoResponse := m.HbeClient.SendBookingInfoRequest(bookingInfoRequest)

		if bookingInfoResponse != nil {
			//fmt.Printf("bookingInfoResponse %v \n", *bookingInfoResponse)
		} else {
			fmt.Printf("bookingInfoResponse NULL \n")
		}

		return bookingInfoResponse
	}
}
