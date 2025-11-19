package action

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"roomres/action/email"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *ItineraryAction) GenerateItineraryCounponPdf(allBookings []interface{}) *model.Coupon {
	var outputB string
	output := ""
	var cnt int
	var dataB struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		Hotel            *repository.Hotel
		HotelAddress     string
		AgencySetting    *repository.AgencySettings
		ProviderInfo     string
		Coupon           string

		NumberOfBooking int

		DisplayPayment        bool
		BillableCurrency      string
		BillablePayNow        float32
		BillablePayAtProperty float32
	}

	var dataT struct {
		Agency             *repository.Agency
		User               *repository.User
		TransferBooking    *repository.TransferBooking
		Profile            *repository.Profile
		AffiliateProfile   *repository.AffiliateProfile
		TransportProvider  string
		ProductDescription string
		Coupon             string
		Email              string
		From               string
		DepartureDateTime  string
		To                 string
		ArrivalDateTime    string
		BookingDate        string
		VehicleType        string
		TransferTime       int
		TransferId         int
		Transfers          []*model.Transfer
		Instructions       *model.Instructions

		NumberOfPax       int
		NumberOfSuitcases int

		AgencySetting *repository.AgencySettings

		NumberOfBooking int
	}

	var dataA struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Attraction       *model.AttractionDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		AgencySetting    *repository.AgencySettings
		ProviderInfo     string
		Coupon           string
		NumberOfBooking  int
	}

	var dataC struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		CarRental        *model.CarRentalDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		AgencySetting    *repository.AgencySettings
		ProviderInfo     string
		Coupon           string
		NumberOfBooking  int
	}

	var dataM struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		MultiTour        *model.MultiTourDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		AgencySetting    *repository.AgencySettings
		Photos           []string
		ProviderInfo     string
		Coupon           string
		NumberOfBooking  int
	}

	fmt.Println("allBookings========>%+v", allBookings)

	for _, booking := range allBookings {

		//bookingType := reflect.TypeOf(booking).String()
		bookingProductType := booking.(repository.IProductType)

		if bookingProductType.GetProductType() == repository.ProductTypeIdHotel {
			var templateB *template.Template
			hotelBooking := booking.(*repository.Booking)
			templateB = resource.CreateCouponTemplate()
			// ----------    voucher for hotel  --------------------------------
			dataB.ResourceHelper = resource.ResourceHelperGlobal
			dataB.Booking = hotelBooking
			if &dataB.Booking != nil {
				cnt++
			}
			dataB.NumberOfBooking = cnt
			dataB.User = m.UserRepository.Get(dataB.Booking.UserId)
			dataB.Agency = m.AgencyRepository.Get(dataB.Booking.AgencyId)
			dataB.AgencySetting = m.AgencyRepository.GetSettings(dataB.Booking.AgencyId)
			dataB.Profile = m.ProfileRepository.Get(dataB.Agency.ProfileId, false)
			dataB.AffiliateProfile = m.AffiliateProfileRepository.Get(dataB.Agency.AffiliateProfileId)
			dataB.Provider = m.ProviderRepository.Get(dataB.Booking.ProfileId)
			dataB.Hotel = m.HotelRepository.Get(dataB.Booking.HotelId)
			dataB.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(dataB.Booking)
			dataB.Coupon = ""
			dataB.HotelAddress = dataB.Booking.BookingDetails.HotelAddress

			if dataB.Booking.HotelPhoneNumber == "" {

				var websiteHotelContent = m.HotelProviderContentAction.GetWebsiteContentByHotelId(dataB.Booking.HotelId)

				if websiteHotelContent != nil {

					dataB.Booking.HotelPhoneNumber = websiteHotelContent.Phone
				}
			}

			if dataB.Booking.ProviderId == repository.HotelCollectProviderId {
				dataB.DisplayPayment = true
				dataB.BillableCurrency = dataB.Booking.BookingDetails.BillableCurrency

				if len(dataB.Booking.BookingDetails.DepositPolicies) > 0 {
					dataB.BillablePayNow = dataB.Booking.BookingDetails.DepositPolicies[0].Amount
					dataB.BillablePayAtProperty = dataB.Booking.BookingDetails.BillableTotal - dataB.Booking.BookingDetails.DepositPolicies[0].Amount
				} else {
					dataB.BillablePayAtProperty = dataB.Booking.BookingDetails.BillableTotal
				}
			}

			var err error
			if &dataB.Booking != nil {
				outputB, err = email.ExecuteTemplate(templateB, &dataB)
				if err != nil {
					//log.Fatal(err)
					fmt.Println(err)
				}
			}
		} else if bookingProductType.GetProductType() == repository.ProductTypeIdTransfer {
			var err error
			var templateT *template.Template
			transferBooking := booking.(*repository.TransferBooking)
			// ----------    voucher for transfer  --------------------------------
			templateT = resource.CreateTransferCouponTemplate()
			details := &model.TransferDetails{}
			dataT.TransferBooking = transferBooking
			err = json.Unmarshal([]byte(dataT.TransferBooking.DetailsJson), &details)
			if err != nil {
				fmt.Println("Unmarshal Error! %s", dataT.TransferBooking.DetailsJson)
			}
			if &dataT.TransferBooking != nil {
				cnt++
			}
			dataT.NumberOfBooking = cnt
			if details.BookingRequest.Response == nil {
				dataT.Transfers = details.BookingRequest.Request.Transfers
				dataT.Instructions = details.BookingRequest.Request.Transfers[0].Instructions
				dataT.TransportProvider = details.BookingRequest.Request.Transfers[0].TransportProvider
				dataT.ProductDescription = details.BookingRequest.Request.Transfers[0].ProductDescription
				dataT.VehicleType = details.BookingRequest.Request.Transfers[0].ProductType
				dataT.TransferTime = details.BookingRequest.Request.Transfers[0].TransferTime
				dataT.TransferId = details.BookingRequest.Request.Transfers[0].TransferId
				dataT.NumberOfSuitcases = details.BookingRequest.Request.Transfers[0].Luggage
			} else {
				dataT.Transfers = details.BookingRequest.Response.Transfers
				dataT.Instructions = details.BookingRequest.Response.Transfers[0].Instructions
				dataT.TransportProvider = details.BookingRequest.Response.Transfers[0].TransportProvider
				dataT.ProductDescription = details.BookingRequest.Response.Transfers[0].ProductDescription
				dataT.VehicleType = details.BookingRequest.Response.Transfers[0].ProductType
				dataT.TransferTime = details.BookingRequest.Response.Transfers[0].TransferTime
				dataT.TransferId = details.BookingRequest.Response.Transfers[0].TransferId
				dataT.NumberOfSuitcases = details.BookingRequest.Response.Transfers[0].Luggage
			}

			dataT.Email = dataT.TransferBooking.Email
			dataT.User = m.UserRepository.Get(dataT.TransferBooking.UserId)
			dataT.Agency = m.AgencyRepository.Get(dataT.TransferBooking.AgencyId)
			dataT.Profile = m.ProfileRepository.Get(dataT.Agency.ProfileId, false)
			dataT.AffiliateProfile = m.AffiliateProfileRepository.Get(dataT.Agency.AffiliateProfileId)
			dataT.Coupon = ""

			//dataT.User = m.UserRepository.Get(dataT.TransferBooking.UserId)
			//dataT.Agency = m.AgencyRepository.Get(dataT.User.AgencyId)
			dataT.AgencySetting = m.AgencyRepository.GetSettings(dataT.TransferBooking.AgencyId)
			//dataT.Profile = m.ProfileRepository.Get(dataT.Agency.ProfileId, false)
			//dataT.AffiliateProfile = m.AffiliateProfileRepository.Get(dataT.Agency.AffiliateProfileId)

			dataT.NumberOfPax = email.NumberOfPax(dataT.Transfers)

			if &dataT.TransferBooking != nil {
				outputB, err = email.ExecuteTemplate(templateT, &dataT)
				if err != nil {
					//log.Fatal(err)
					fmt.Println(err)
				}
			}
		} else if bookingProductType.GetProductType() == repository.ProductTypeIdAttraction {

			var templateA *template.Template
			attractionBooking := booking.(*repository.Booking)
			templateA = resource.CreateAttractionCouponTemplate()
			// ----------    voucher for hotel  --------------------------------
			dataA.ResourceHelper = resource.ResourceHelperGlobal
			dataA.Booking = attractionBooking

			if &dataA.Booking != nil {
				cnt++
			}

			attraction, errA := model.NewAttractionBookingDbFromBooking(dataA.Booking)

			if errA != nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("GenerateCustomerAttractionCoupon Error %v", *dataA.Booking),
					fmt.Sprintf("%s", errA),
				)

				return nil
			}

			dataA.Attraction = attraction.Details

			dataA.NumberOfBooking = cnt
			dataA.User = m.UserRepository.Get(dataA.Booking.UserId)
			dataA.Agency = m.AgencyRepository.Get(dataA.Booking.AgencyId)
			dataA.AgencySetting = m.AgencyRepository.GetSettings(dataA.Booking.AgencyId)
			dataA.Profile = m.ProfileRepository.Get(dataA.Agency.ProfileId, false)
			dataA.AffiliateProfile = m.AffiliateProfileRepository.Get(dataA.Agency.AffiliateProfileId)
			dataA.Provider = m.ProviderRepository.Get(dataA.Booking.ProfileId)
			dataA.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(dataA.Booking)
			dataA.Coupon = ""
			var err error
			if &dataA.Booking != nil {
				outputB, err = email.ExecuteTemplate(templateA, &dataA)
				if err != nil {
					//log.Fatal(err)
					fmt.Println(err)
				}
			}
		} else if bookingProductType.GetProductType() == repository.ProductTypeIdCarRental {

			var templateA *template.Template
			carrentalBooking := booking.(*repository.Booking)
			templateA = resource.CreateCarRentalCouponTemplate()
			// ----------    voucher for hotel  --------------------------------
			dataC.ResourceHelper = resource.ResourceHelperGlobal
			dataC.Booking = carrentalBooking

			if &dataC.Booking != nil {
				cnt++
			}

			carrental, errA := model.NewCarRentalBookingDbFromBooking(dataC.Booking)

			if errA != nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("GenerateCustomerCarRentslCoupon Error %v", *dataC.Booking),
					fmt.Sprintf("%s", errA),
				)

				return nil
			}

			dataC.CarRental = carrental.Details

			dataC.NumberOfBooking = cnt
			dataC.User = m.UserRepository.Get(dataC.Booking.UserId)
			dataC.Agency = m.AgencyRepository.Get(dataC.Booking.AgencyId)
			dataC.AgencySetting = m.AgencyRepository.GetSettings(dataC.Booking.AgencyId)
			dataC.Profile = m.ProfileRepository.Get(dataC.Agency.ProfileId, false)
			dataC.AffiliateProfile = m.AffiliateProfileRepository.Get(dataC.Agency.AffiliateProfileId)
			dataC.Provider = m.ProviderRepository.Get(dataC.Booking.ProfileId)
			dataC.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(dataC.Booking)
			dataC.Coupon = ""
			var err error
			if &dataC.Booking != nil {
				outputB, err = email.ExecuteTemplate(templateA, &dataC)
				if err != nil {
					//log.Fatal(err)
					fmt.Println(err)
				}
			}
		} else if bookingProductType.GetProductType() == repository.ProductTypeIdMultiTour {

			var templateA *template.Template
			multitourBooking := booking.(*repository.Booking)
			templateA = resource.CreateMultiTourCouponTemplate()
			// ----------    voucher for hotel  --------------------------------
			dataM.ResourceHelper = resource.ResourceHelperGlobal
			dataM.Booking = multitourBooking

			if &dataM.Booking != nil {
				cnt++
			}

			multitour, errA := model.NewMultiTourBookingDbFromBooking(dataM.Booking)

			if errA != nil {

				m.Context.Log.LogEvent(utils.EventTypeError,
					fmt.Sprintf("GenerateCustomerMultiTourCoupon Error %v", *dataM.Booking),
					fmt.Sprintf("%s", errA),
				)

				return nil
			}

			dataM.MultiTour = multitour.Details

			if multitour.Details.ActivityDetail != nil {
				if multitour.Details.ActivityDetail.Photos != nil {
					for _, photo := range multitour.Details.ActivityDetail.Photos {
						fmt.Println("photo===>", "https://imgcdn.bokun.tools"+photo.FileName)
						dataM.Photos = append(dataM.Photos, "https://imgcdn.bokun.tools"+photo.FileName)
					}
				}
			}

			dataM.NumberOfBooking = cnt
			dataM.User = m.UserRepository.Get(dataM.Booking.UserId)
			dataM.Agency = m.AgencyRepository.Get(dataM.Booking.AgencyId)
			dataM.AgencySetting = m.AgencyRepository.GetSettings(dataM.Booking.AgencyId)
			dataM.Profile = m.ProfileRepository.Get(dataM.Agency.ProfileId, false)
			dataM.AffiliateProfile = m.AffiliateProfileRepository.Get(dataM.Agency.AffiliateProfileId)
			dataM.Provider = m.ProviderRepository.Get(dataM.Booking.ProfileId)
			dataM.ProviderInfo = m.EmailAction.GenerateBookingProviderInfo(dataM.Booking)
			dataM.Coupon = ""
			var err error
			if &dataM.Booking != nil {
				outputB, err = email.ExecuteTemplate(templateA, &dataM)
				if err != nil {
					//log.Fatal(err)
					fmt.Println(err)
				}
			}
		}

		output += outputB
	}

	// ------------------ Local test for email  -----------------------------------------
	email_itinerary, err := os.OpenFile(
		"../temp/email_itinerary_hold.html",
		os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
		0666,
	)

	if err != nil {
		// print it out
		fmt.Println("File open fail!")
	}
	defer email_itinerary.Close()

	byteSlice := []byte(output)
	_, err = email_itinerary.Write(byteSlice)
	if err != nil {
		fmt.Println("File writing fail!")
	}

	// ------------------   voucher combining -----------------------------------------

	couponPdf, _ := m.EmailAction.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	return &model.Coupon{Body: couponPdf.Pdf}
}

func (m *ItineraryAction) ItineraryVoucher(request *repository.ItineraryVoucherRequest) *model.Coupon {

	itinerary := m.GetConfirmedItinerary(request.ItineraryId)

	couponAttachments := []*utils.EmailAttachment{}

	// if data.Booking.Status == repository.BookingStatusConfirmed {

	coupon := m.GenerateItineraryCounponPdf(itinerary.AllBookings)

	if coupon != nil {
		couponAttachments = append(couponAttachments,
			&utils.EmailAttachment{
				Type:      "application/pdf",
				Name:      fmt.Sprintf("Voucher%d.pdf", request.ItineraryId),
				ContentId: "Itinerary Voucher",
				Payload:   coupon.Body,
			},
		)
	}
	return coupon
}

func (m *ItineraryAction) GetPropertyLocation(description string) string {

	return utils.GetPropertyLocation(description)
}
