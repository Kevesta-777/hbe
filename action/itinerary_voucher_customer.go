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
	"time"
)

type TransferBookingFlightInfo struct {
	PickupTime   string
	FlightTime   string
	FlightNumber string
	CruiseLabel  string
	CruiseTime   string
}

func (m *ItineraryAction) GenerateTransferBookingFlightInfo(
	transferBooking *repository.TransferBooking,
	transferDetails *model.TransferDetails,
) *TransferBookingFlightInfo {

	info := &TransferBookingFlightInfo{}

	info.PickupTime = transferBooking.PickupOneway.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)

	//fmt.Printf("qq0->> %v \n", *transferDetails.BookingRequest)

	if transferDetails.BookingRequest != nil && len(transferDetails.BookingRequest.Request.Transfers) > 0 {

		transfer := transferDetails.BookingRequest.Request.Transfers[0]

		if transfer.FromDetails.Flight != nil {

			//fmt.Printf("qq1->> %s \n", transfer.FromDetails.Flight.ArrivalDateTime)

			flightTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Flight.ArrivalDateTime)

			if err == nil {
				info.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}

			info.FlightNumber = transfer.FromDetails.Flight.FlightNumber
		}

		if transfer.ToDetails.Flight != nil {

			//fmt.Printf("qq2->> %s \n", transfer.ToDetails.Flight.DepartureDateTime)

			flightTime, err := time.Parse(utils.LayoutUTC, transfer.ToDetails.Flight.DepartureDateTime)

			if err == nil {
				info.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}

			info.FlightNumber = transfer.ToDetails.Flight.FlightNumber
		}

		if transfer.FromDetails.Cruise != nil {

			cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Cruise.ArrivalDateTime)

			if err == nil {
				info.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}

			info.CruiseLabel = "Arrival Time:"
		}

		if transfer.ToDetails.Cruise != nil {

			cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.ToDetails.Cruise.DepartureDateTime)

			if err == nil {
				info.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}

			info.CruiseLabel = "Departure Time:"
		}

	}

	return info
}

func (m *ItineraryAction) GenerateItineraryCouponPdfForCustomer(itinerary *model.Itinerary, request *model.ItineraryVoucherForCustomerRequest) *model.Coupon {
	var output string

	type TemplateBooking struct {
		ProductTypeId int

		Booking                  *model.CustomBooking
		TransferBooking          *repository.TransferBooking
		Transfer                 *repository.Transfer
		Attraction               *model.ActivityDetail
		AttractionBookingRequest *model.AttractionBookingRequest
		CarRental                *model.CarRentalDetails
		CarRentalBookingRequest  *model.CarRentalBookingRequest
		MultiTour                *model.MultiTourDetails
		MultiTourBookingRequest  *model.MultiTourBookingRequest

		NonRefundable bool

		TransferInfo *TransferBookingFlightInfo
	}

	var data struct {
		User             *repository.User
		Agency           *repository.Agency
		Profile          *repository.Profile
		CustomerName     string
		Total            string
		ProfileCurrency  string
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		AgencySetting    *repository.AgencySettings
		ProviderInfo     string
		NumberOfBooking  int

		Coupon           string
		ShowEachPrice    bool
		ShowDetail       bool
		ShowCancelPolicy bool
		ShowTotalPrice   bool
		ShowAgentNotes   bool
		AgentNotes       string

		TemplateBookings []*TemplateBooking
	}

	var template *template.Template
	var err error
	template = resource.CreateItineraryForCustomerCouponTemplate()
	if len(itinerary.AllBookings) > 0 {
		for _, booking := range itinerary.AllBookings {

			//bookingType := reflect.TypeOf(booking.BookingData).String()
			bookingProductType := booking.BookingData.(repository.IProductType)

			if bookingProductType.GetProductType() == repository.ProductTypeIdHotel {

				nonRefundable := true
				hb := booking.BookingData.(*repository.Booking)
				dataB := &repository.Booking{}
				dataB.Total = hb.Total
				dataB.ProfileCurrency = hb.ProfileCurrency
				dataB.CheckInDisplay = hb.CheckInDisplay
				dataB.CheckOutDisplay = hb.CheckOutDisplay
				dataB.RoomType = hb.RoomType
				if hb.Hotel != nil {
					dataB.Hotel = &repository.Hotel{
						Name:     hb.Hotel.Name,
						City:     hb.Hotel.City,
						Country:  hb.Hotel.Country,
						Address1: hb.Hotel.Address1,
						Address2: hb.Hotel.Address2,
						HotelImages: []*repository.HotelImage{
							{
								ImageUrl: hb.Hotel.HotelImages[0].ImageUrl,
							},
						},
					}
				} else {
					dataB.Hotel = &repository.Hotel{
						Name:     "",
						City:     "",
						Country:  "",
						Address1: "",
						Address2: "",
						HotelImages: []*repository.HotelImage{
							{
								ImageUrl: "",
							},
						},
					}
				}
				if hb.BookingDetails != nil {
					rooms := []*repository.BookingRoom{}
					if len(hb.BookingDetails.Rooms) > 0 {
						for _, ele := range hb.BookingDetails.Rooms {
							room := &repository.BookingRoom{}
							guests := []*repository.BookingRoomGuest{}
							for _, pax := range ele.Guests {
								guest := &repository.BookingRoomGuest{}
								guest.FirstName = pax.FirstName
								guest.LastName = pax.LastName
								guest.Title = pax.Title
								guest.Age = pax.Age
								guests = append(guests, guest)
							}
							room.Guests = guests
							room.Adults = ele.Adults
							room.Children = ele.Children
							room.BoardType = ele.BoardType
							rooms = append(rooms, room)
						}
					}
					dataB.BookingDetails = &repository.BookingDetails{
						Rooms:          rooms,
						RoomNRF:        hb.BookingDetails.RoomNRF,
						CancelPolicies: hb.BookingDetails.CancelPolicies,
					}

					cancellationDealine, err := time.Parse(utils.LayoutYYYYMMDD, hb.BookingDetails.CancellationDeadline)

					if err == nil {

						nonRefundable = utils.GetCurrentLocalCompanyTime().After(cancellationDealine)
					}
				}

				data.TemplateBookings = append(data.TemplateBookings, &TemplateBooking{
					Booking: &model.CustomBooking{
						BookingData:      dataB,
						HotelDescription: booking.HotelDescription,
					},
					ProductTypeId:   repository.ProductTypeIdHotel,
					TransferBooking: nil,
					Transfer:        nil,
					NonRefundable:   nonRefundable,
				})

			} else if bookingProductType.GetProductType() == repository.ProductTypeIdTransfer {

				nonRefundable := true
				tb := booking.BookingData.(*repository.TransferBooking)
				dataT := &repository.TransferBooking{}
				dataT.TotalPrice = tb.TotalPrice
				dataT.PickupOneway = tb.PickupOneway
				dataT.CancelPolicy = tb.CancelPolicy
				details := &model.TransferDetails{}
				dataT = tb
				err = json.Unmarshal([]byte(dataT.DetailsJson), &details)
				if err != nil {
					fmt.Println("Unmarshal Error! %s", dataT.DetailsJson)
				}
				dataT.Transfers = details.BookingRequest.Request.Transfers
				for _, transfer := range details.BookingRequest.Request.Transfers {
					transfer.ProductImage = utils.GetImageUrlByProductType(transfer.ProductType)
				}

				cancellationDeadline := m.TransferAction.GenerateCancelDeadline(tb.PickupOneway)

				nonRefundable = utils.GetCurrentLocalCompanyTime().After(cancellationDeadline)

				info := m.GenerateTransferBookingFlightInfo(tb, details)

				data.TemplateBookings = append(data.TemplateBookings, &TemplateBooking{
					ProductTypeId:   repository.ProductTypeIdTransfer,
					Booking:         nil,
					TransferBooking: dataT,
					Transfer:        nil,
					NonRefundable:   nonRefundable,
					TransferInfo:    info,
				})

			} else if bookingProductType.GetProductType() == repository.ProductTypeIdAttraction {

				nonRefundable := true
				booking := booking.BookingData.(*repository.Booking)

				attraction, err := model.NewAttractionBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				cancellationDealine, err := time.Parse(utils.LayoutYYYYMMDD, m.AttractionAction.GenerateCancelDeadline(attraction))

				if err == nil {

					nonRefundable = utils.GetCurrentLocalCompanyTime().After(cancellationDealine)
				}

				if attraction.Details.ActivityDetail == nil || attraction.Details.ActivityDetail.Modalities == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer attraction.Details.ActivityDetail, attraction.Details.ActivityDetail.Modalities NULL", booking.BookingId)
					continue
				}

				data.TemplateBookings = append(data.TemplateBookings, &TemplateBooking{
					ProductTypeId:            repository.ProductTypeIdAttraction,
					Attraction:               attraction.Details.ActivityDetail,
					AttractionBookingRequest: attraction.Details.BookingRequest,
					Booking: &model.CustomBooking{
						BookingData: booking,
					},
					TransferBooking: nil,
					Transfer:        nil,
					NonRefundable:   nonRefundable,
				})
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdCarRental {

				nonRefundable := true
				booking := booking.BookingData.(*repository.Booking)

				carrental, err := model.NewCarRentalBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				cancellationDealine, err := time.Parse(utils.LayoutYYYYMMDD, m.CarRentalAction.GenerateCancelDeadline(carrental))

				if err == nil {

					nonRefundable = utils.GetCurrentLocalCompanyTime().After(cancellationDealine)
				}

				if carrental.Details == nil || carrental.Details.RateDetail == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer carrental.Details.RateDetail NULL", booking.BookingId)
					continue
				}

				data.TemplateBookings = append(data.TemplateBookings, &TemplateBooking{
					ProductTypeId:           repository.ProductTypeIdCarRental,
					CarRental:               carrental.Details,
					CarRentalBookingRequest: carrental.Details.BookingRequest,
					Booking: &model.CustomBooking{
						BookingData: booking,
					},
					Attraction:               nil,
					AttractionBookingRequest: nil,
					TransferBooking:          nil,
					Transfer:                 nil,
					NonRefundable:            nonRefundable,
				})
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdMultiTour {

				nonRefundable := true
				booking := booking.BookingData.(*repository.Booking)

				multitour, err := model.NewMultiTourBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				cancellationDealine, err := time.Parse(utils.LayoutYYYYMMDD, m.MultiTourAction.GenerateCancelDeadline(multitour))

				if err == nil {

					nonRefundable = utils.GetCurrentLocalCompanyTime().After(cancellationDealine)
				}

				if multitour.Details.ActivityDetail == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer attraction.Details.ActivityDetail NULL", booking.BookingId)
					continue
				}

				data.TemplateBookings = append(data.TemplateBookings, &TemplateBooking{
					ProductTypeId:           repository.ProductTypeIdAttraction,
					MultiTour:               multitour.Details,
					MultiTourBookingRequest: multitour.Details.BookingRequest,
					Booking: &model.CustomBooking{
						BookingData: booking,
					},
					TransferBooking: nil,
					Transfer:        nil,
					NonRefundable:   nonRefundable,
				})
			}
		}
	}
	data.Total = fmt.Sprintf("%.2f", request.NewTotal)
	data.User = m.UserRepository.Get(itinerary.UserId)
	data.Agency = m.AgencyRepository.Get(itinerary.AgencyId)
	data.AgencySetting = m.AgencyRepository.GetSettings(itinerary.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.CustomerName = itinerary.Name
	data.ShowEachPrice = request.ShowEachPrice
	data.ShowDetail = request.ShowDetail
	data.ShowCancelPolicy = request.ShowCancelPolicy
	data.ShowTotalPrice = request.ShowTotalPrice
	data.ShowAgentNotes = request.ShowAgentNotes
	data.AgentNotes = request.AgentNotes
	//data.NumberOfBooking = len(itinerary.AllBookings)
	output, err = email.ExecuteTemplate(template, &data)
	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	// ------------------ Local test for email  -----------------------------------------
	email_itinerary, err := os.OpenFile(
		"../../email_itinerary_hold.html",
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

func (m *ItineraryAction) ItineraryVoucherForCustomer(request *model.ItineraryVoucherForCustomerRequest) *model.Coupon {

	var totalPrice float32
	newPrices := []*repository.NewPriceInfo{}

	if len(request.NewPriceList) > 0 {
		for _, item := range request.NewPriceList {
			newPrice := &repository.NewPriceInfo{}

			newPrice.BookingId = item.BookingId
			newPrice.ProductTypeId = item.ProductTypeId
			newPrice.BookingTotal = item.BookingTotal
			totalPrice = totalPrice + item.BookingTotal
			newPrices = append(newPrices, newPrice)
		}
	}

	itinerary := m.GetItinerary(request.ItineraryId)

	newItinerary := m.ConvertItineraryForCustomer(itinerary, newPrices)

	couponAttachments := []*utils.EmailAttachment{}

	coupon := m.GenerateItineraryCouponPdfForCustomer(newItinerary, request)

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

func (m *ItineraryAction) ConvertItineraryForCustomer(itinerary *repository.Itinerary, requests []*repository.NewPriceInfo) *model.Itinerary {

	newItinerary := &model.Itinerary{
		Id:                itinerary.Id,
		UserId:            itinerary.UserId,
		AgencyId:          itinerary.AgencyId,
		ProfileId:         itinerary.ProfileId,
		Name:              itinerary.Name,
		NumHotels:         itinerary.NumHotels,
		HotelNames:        itinerary.HotelNames,
		TotalChargeAmount: itinerary.TotalChargeAmount,
		ProfileCurrency:   itinerary.ProfileCurrency,
		AllBookings:       []*model.CustomBooking{},
	}

	if len(itinerary.AllBookings) > 0 {
		for _, booking := range itinerary.AllBookings {
			newBooking := &model.CustomBooking{
				BookingData: booking,
			}

			//bookingType := reflect.TypeOf(booking).String()
			bookingProductType := booking.(repository.IProductType)

			if bookingProductType.GetProductType() == repository.ProductTypeIdHotel {
				hb := booking.(*repository.Booking)
				for _, request := range requests {
					if hb.BookingId == request.BookingId {
						if request.ProductTypeId == repository.ProductTypeIdHotel {
							hb.Total = request.BookingTotal
						}
					}
				}

				/*
					if m.HotelDescriptionRepository.Get(hb.HotelId) != nil {
						newBooking.HotelDescription = m.GetPropertyLocation(m.HotelDescriptionRepository.Get(hb.HotelId).PropertyDescription)

					}
				*/

				if hotelDescription := m.HotelProviderContentAction.GetHotelDescription(hb.HotelId); hotelDescription != nil {
					newBooking.HotelDescription = m.GetPropertyLocation(hotelDescription.PropertyDescription)
				}

			} else if bookingProductType.GetProductType() == repository.ProductTypeIdTransfer {
				tb := booking.(*repository.TransferBooking)
				for _, request := range requests {
					if tb.Id == request.BookingId {
						if request.ProductTypeId == repository.ProductTypeIdTransfer {
							tb.TotalPrice = request.BookingTotal
						}
					}
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdAttraction {
				hb := booking.(*repository.Booking)
				for _, request := range requests {
					if hb.BookingId == request.BookingId {
						if request.ProductTypeId == repository.ProductTypeIdAttraction {
							hb.Total = request.BookingTotal
						}
					}
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdCarRental {
				hb := booking.(*repository.Booking)
				for _, request := range requests {
					if hb.BookingId == request.BookingId {
						if request.ProductTypeId == repository.ProductTypeIdCarRental {
							hb.Total = request.BookingTotal
						}
					}
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdMultiTour {
				hb := booking.(*repository.Booking)
				for _, request := range requests {
					if hb.BookingId == request.BookingId {
						if request.ProductTypeId == repository.ProductTypeIdMultiTour {
							hb.Total = request.BookingTotal
						}
					}
				}
			} else {
				continue
			}

			newItinerary.AllBookings = append(newItinerary.AllBookings, newBooking)
		}
	}

	return newItinerary
}
