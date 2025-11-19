package action

import (
	"encoding/json"
	"fmt"
	utils2 "roomres/action/utils"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryCustomerUrlAction) GetCustomerQuoteWithItinerary(request *model.RequestItineraryQuote) (*model.ResponseItineraryQuote, error) {
	responseCustomerQuoteStep1Open, err := m.CustomerQuoteStep1Open(&model.RequestItineraryCustomerUrlStep1Open{
		ItineraryId: request.ItineraryId,
		UserId:      request.UserId,
		AgencyId:    request.AgencyId,
	})

	if err != nil {
		return nil, err
	}

	customerQuote, err := m.GetCustomerQuoteById(request.QuoteId)
	if err != nil {
		return nil, err
	}
	return &model.ResponseItineraryQuote{
		Itinerary: responseCustomerQuoteStep1Open.Itinerary,

		AgencyLogo: customerQuote.AgencyLogo,
		AgencyName: customerQuote.AgencyName,

		CustomerQuote: customerQuote.CustomerQuote,
	}, nil
}

func (m *ItineraryCustomerUrlAction) UpdateCustomerQuote(request *model.RequestItineraryCustomerUrlStep1Confirm) (*model.ResponseItineraryCustomerUrlStep1Confirm, error) {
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

	itinerary := m.ItineraryAction.GetItineraryForQuote(request.ItineraryId)

	newItinerary := m.ItineraryAction.ConvertItineraryForCustomer(itinerary, newPrices)

	oldItineraryQuota := m.ItineraryQuotaRepository.Get(request.QuoteId)
	itineraryQuota := m.GenerateItineraryGenerateItineraryQuota(newItinerary, request, itinerary.FirstCheckInString)

	quotaDetailsJsonStr, _ := json.Marshal(itineraryQuota)
	ret := m.ItineraryQuotaRepository.Save(&repository.ItineraryQuota{
		Id:               oldItineraryQuota.Id,
		ItineraryId:      oldItineraryQuota.ItineraryId,
		AgencyId:         oldItineraryQuota.AgencyId,
		UserId:           oldItineraryQuota.UserId,
		QuotaDetailsJson: string(quotaDetailsJsonStr),
		CreatedAt:        oldItineraryQuota.CreatedAt,
		UpdatedAt:        time.Now().UTC(),
		QuotaGuid:        oldItineraryQuota.QuotaGuid,
		IsDefault:        oldItineraryQuota.IsDefault,
	})

	m.ItineraryQuotaRepository.UpdateDefaultQuota(ret.Id, ret.ItineraryId, ret.AgencyId)

	return &model.ResponseItineraryCustomerUrlStep1Confirm{
		Id:   ret.Id,
		Guid: ret.QuotaGuid,
	}, nil
}

func (m *ItineraryCustomerUrlAction) UpdateItineraryQuota(itineraryQuota *repository.ItineraryQuota, itinerary *model.Itinerary, request *model.RequestItineraryCustomerUrlStep1Confirm, firstCheckIn string) *model.ItineraryQuota {
	data := &model.ItineraryQuota{
		Hotels:      []*model.HotelInfoForCustomer{},
		Transfers:   []*model.TransferInfoForCustomer{},
		Attractions: []*model.AttractionInfoForCustomer{},
		CarRentals:  []*model.CarRentalInfoForCustomer{},
	}
	lastCheckOut := ""
	adultsCount := 0
	childrenCount := 0

	if len(itinerary.AllBookings) > 0 {
		fmt.Println("itinerary.AllBookings length", len(itinerary.AllBookings))

		var firstBooking *model.CustomBooking = nil
		var hotelImage string = ""
		var hotelId int = 0
		for _, booking := range itinerary.AllBookings {
			bookingProductType := booking.BookingData.(repository.IProductType)

			if bookingProductType.GetProductType() == repository.ProductTypeIdHotel {
				if firstBooking == nil {
					firstBooking = booking
				}
				hb := booking.BookingData.(*repository.Booking)
				dataB := &model.HotelInfoForCustomer{}
				dataB.Total = hb.Total
				dataB.ProfileCurrency = hb.ProfileCurrency
				dataB.CheckIn = hb.CheckIn.Format("2006-01-02")
				dataB.CheckOut = hb.CheckOut.Format("2006-01-02")
				dataB.CheckInDisplay = hb.CheckInDisplay
				dataB.CheckOutDisplay = hb.CheckOutDisplay
				dataB.RoomType = hb.RoomType
				if hotelId == 0 {
					hotelId = hb.HotelId
				}

				roomRateCode := ""

				if hb.BookingDetails != nil {

					roomRateCode = hb.BookingDetails.RoomRateCode

					dataB.NoRooms = len(hb.BookingDetails.Rooms)
					adults := 0
					children := 0

					if len(hb.BookingDetails.Rooms) > 0 {
						dataB.BoardType = hb.BookingDetails.Rooms[0].BoardType
						adults += hb.BookingDetails.Rooms[0].Adults
						children += hb.BookingDetails.Rooms[0].Children
					}
					dataB.Adults = adults
					dataB.Children = children

					if adults > adultsCount {
						adultsCount = adults
					}
					if children > childrenCount {
						childrenCount = children
					}

					dataB.RoomNRF = hb.BookingDetails.RoomNRF
					dataB.Breakfast = hb.BookingDetails.Breakfast
					dataB.HotelNotes = hb.BookingDetails.HotelNotes
					dataB.HotelAddress = hb.BookingDetails.HotelAddress
					dataB.CancelPolicies = hb.BookingDetails.CancelPolicies

					dataB.Rooms = []*model.SimpleRoomInfo{}
					for _, room := range hb.BookingDetails.Rooms {
						guests := []*model.RoomGuest{}
						for _, guest := range room.Guests {
							guests = append(guests, &model.RoomGuest{
								FirstName: guest.FirstName,
								LastName:  guest.LastName,
								Title:     guest.Title,
							})
						}
						dataB.Rooms = append(dataB.Rooms, &model.SimpleRoomInfo{
							Adults:    room.Adults,
							Children:  room.Children,
							BoardType: room.BoardType,
							Guests:    guests,
						})
					}
				}

				if hb.Hotel != nil {
					if hotelImage == "" {
						hotelImage = hb.Hotel.HotelImages[0].ImageUrl
					}

					hotel := m.HotelProviderContentAction.GetFullInfo(hb.HotelId)
					dataB.HotelName = hb.Hotel.Name
					dataB.City = hb.Hotel.City
					dataB.Country = hb.Hotel.Country
					dataB.Address1 = hb.Hotel.Address1
					dataB.Address2 = hb.Hotel.Address2

					hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
						utils2.GetProviderIdForMapping(hb.ProviderId), hb.HotelId)
					var hotelProviderRooms *hotelprovidercontent.Rooms = nil
					if len(hotelMappings) > 0 {
						hotelProviderRooms = m.HotelProviderContentAction.GetRooms(
							hb.ProviderId,
							hotelMappings[0].SupplierId)
					}

					if dataB.HotelImageUrl == "" && len(hb.Hotel.HotelImages) > 0 {
						dataB.HotelImageUrl = hb.Hotel.HotelImages[0].ImageUrl
					}

					dataB.HotelImages = []string{}
					if hotelProviderRooms != nil && hotelProviderRooms.Rooms != nil {

						roomCode := m.ExtractRoomCode(hb.ProviderId, roomRateCode)

						for _, room := range hotelProviderRooms.Rooms {

							if room.Code != roomCode {
								continue
							}

							if room.Images != nil && len(room.Images) > 0 {
								for _, image := range room.Images {
									dataB.HotelImages = append(dataB.HotelImages, image.Urls[0].ImageUrl)
								}
							}
						}
					}
					for _, hotelImage := range hotel.HotelImages {
						dataB.HotelImages = append(dataB.HotelImages, hotelImage.ImageUrl)
					}
					dataB.FullAddress = hotel.FullAddressFromContent
				}

				dataB.HotelDescription = booking.HotelDescription
				dataB.ProductTypeId = repository.ProductTypeIdHotel

				data.Hotels = append(data.Hotels, dataB)

				if dataB.CheckOut > lastCheckOut {
					lastCheckOut = dataB.CheckOut
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdTransfer {
				tb := booking.BookingData.(*repository.TransferBooking)
				dataT := &model.TransferInfoForCustomer{
					ProductTypeId: repository.ProductTypeIdTransfer,
				}
				dataT.Total = tb.TotalPrice
				dataT.Currency = tb.ProfileCurrency
				dataT.CancelPolicy = tb.CancelPolicy
				details := &model.TransferDetails{}
				json.Unmarshal([]byte(tb.DetailsJson), &details)
				transfer := details.BookingRequest.Request.Transfers[0]
				dataT.ProductImage = utils.GetImageUrlByProductTypeNoBackgroundFromUrl(utils.GetImageUrlByProductType(transfer.ProductType))

				//flightInfo := m.GenerateTransferBookingFlightInfo(tb, details)

				dataT.ProductType = transfer.ProductType
				dataT.FromName = transfer.FromDetails.Name
				dataT.ToName = transfer.ToDetails.Name
				//pickupTime, _ := time.Parse(details.BookingRequest.PickupOneway, "2006-01-02T15:04:05")
				dataT.PickupTime = tb.PickupOneway.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
				dataT.PickupOneway = tb.PickupOneway
				dataT.MaxPax = transfer.MaxPax
				dataT.Luggage = transfer.Luggage
				dataT.Firstname = tb.Firstname
				dataT.Lastname = tb.Lastname
				dataT.Email = tb.Email

				data.Transfers = append(data.Transfers, dataT)
				if transfer.FromDetails.Flight != nil {

					flightTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Flight.ArrivalDateTime)

					if err == nil {
						dataT.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.FlightNumber = transfer.FromDetails.Flight.FlightNumber
					dataT.Terminal = transfer.FromDetails.Flight.Terminal
					dataT.OriginAirport = transfer.FromDetails.Flight.OriginAirport
					dataT.DestinationAirport = transfer.FromDetails.Flight.DestinationAirport
				}

				if transfer.ToDetails.Flight != nil {

					//fmt.Printf("qq2->> %s \n", transfer.ToDetails.Flight.DepartureDateTime)

					flightTime, err := time.Parse(utils.LayoutUTC, transfer.ToDetails.Flight.DepartureDateTime)

					if err == nil {
						dataT.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.FlightNumber = transfer.ToDetails.Flight.FlightNumber
					dataT.Terminal = transfer.ToDetails.Flight.Terminal
					dataT.OriginAirport = transfer.ToDetails.Flight.OriginAirport
					dataT.DestinationAirport = transfer.ToDetails.Flight.DestinationAirport
				}

				if transfer.FromDetails.Cruise != nil {

					cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Cruise.ArrivalDateTime)

					if err == nil {
						dataT.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.CruiseLabel = "Arrival Time:"
				}

				if transfer.ToDetails.Cruise != nil {

					//cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Cruise.DepartureDateTime)
					cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.ToDetails.Cruise.DepartureDateTime)

					if err == nil {
						dataT.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.CruiseLabel = "Departure Time:"
				}

				if dataT.PickupOneway.Format(utils.LayoutYYYYMMDDHHMMSS) > lastCheckOut {
					lastCheckOut = dataT.PickupOneway.Format(utils.LayoutYYYYMMDD)
				}

			} else if bookingProductType.GetProductType() == repository.ProductTypeIdAttraction {
				if firstBooking == nil {
					firstBooking = booking
				}

				booking := booking.BookingData.(*repository.Booking)

				attraction, err := model.NewAttractionBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				if attraction.Details.ActivityDetail == nil || attraction.Details.ActivityDetail.Modalities == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer attraction.Details.ActivityDetail, attraction.Details.ActivityDetail.Modalities NULL", booking.BookingId)
					continue
				}

				imageUrls := attraction.Details.ActivityDetail.Content.Images
				images := []string{}
				for _, imageUrl := range imageUrls {
					image := From(imageUrl.Urls).Where(func(i interface{}) bool {
						sizeType := i.(*model.ActivityImageUrl).SizeType

						return sizeType == "LARGE" || sizeType == "LARGE2"
					}).First()

					images = append(images, image.(*model.ActivityImageUrl).Resource)
				}

				dataA := &model.AttractionInfoForCustomer{
					ProductTypeId:   repository.ProductTypeIdAttraction,
					Image:           images[0],
					Images:          images,
					Name:            attraction.Details.ActivityDetail.Name,
					ModalityName:    attraction.Details.ActivityDetail.Modalities[0].Name,
					From:            attraction.Details.BookingRequest.From,
					To:              attraction.Details.BookingRequest.To,
					Summary:         attraction.Details.ActivityDetail.Content.Summary,
					Description:     attraction.Details.ActivityDetail.Content.Description,
					CheckIn:         booking.CheckIn.Format("2006-01-02"),
					CheckOut:        booking.CheckOut.Format("2006-01-02"),
					CheckInDisplay:  booking.CheckInDisplay,
					CheckOutDisplay: booking.CheckOutDisplay,
					Total:           booking.Total,
					ProfileCurrency: booking.ProfileCurrency,
					NonRefundable:   booking.IsNonRefundable(),
				}
				attractionChildren := 0
				attractionAdults := 0
				for _, pax := range attraction.Details.BookingRequest.Paxes {
					if pax.Type == "CHILD" {
						attractionChildren++
					} else {
						attractionAdults++
					}

					dataA.Paxes = append(dataA.Paxes, &model.PaxInfo{
						Firstname: pax.Firstname,
						Lastname:  pax.Lastname,
					})
				}

				if attractionAdults > adultsCount {
					adultsCount = attractionAdults
				}
				if attractionChildren > childrenCount {
					childrenCount = attractionChildren
				}

				data.Attractions = append(data.Attractions, dataA)

				if dataA.CheckOut > lastCheckOut {
					lastCheckOut = dataA.CheckOut
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdCarRental {
				if firstBooking == nil {
					firstBooking = booking
				}

				booking := booking.BookingData.(*repository.Booking)

				carrental, err := model.NewCarRentalBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				if carrental.Details.RateDetail == nil || carrental.Details.RateDetail.RentalRate == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer attraction.Details.ActivityDetail, attraction.Details.ActivityDetail.Modalities NULL", booking.BookingId)
					continue
				}

				dataA := &model.CarRentalInfoForCustomer{
					ProductTypeId: repository.ProductTypeIdCarRental,
					Total:         booking.Total,
					VehicleName:   carrental.Details.GetName(),
					VehicleCode:   carrental.Details.RateDetail.Vehicle.Code,
					PickupTime:    carrental.Details.GetPickupTime(),
					DropoffTime:   carrental.Details.GetDropoffTime(),
					FromLocation:  carrental.Details.GetFromLocation(),
					ToLocation:    carrental.Details.GetToLocation(),
					Image:         carrental.Details.GetVehicleImage(),
					Currency:      carrental.Details.RateDetail.TotalCharge.CurrencyCode,
					Passengers:    carrental.Details.GetPassengers(),
					Doors:         carrental.Details.GetDoors(),
					Bags:          carrental.Details.GetBags(),
					Automatic:     carrental.Details.IsAutomatic(),
					AirCondition:  carrental.Details.IsAirCondition(),

					CheckIn:         booking.CheckIn.Format("2006-01-02"),
					CheckOut:        booking.CheckOut.Format("2006-01-02"),
					CheckInDisplay:  booking.CheckInDisplay,
					CheckOutDisplay: booking.CheckOutDisplay,
				}

				data.CarRentals = append(data.CarRentals, dataA)
				if dataA.CheckOut > lastCheckOut {
					lastCheckOut = dataA.CheckOut
				}
			}
		}

		//destination url work
		city := ""
		country := ""
		if firstBooking != nil {
			bookingProductType := firstBooking.BookingData.(repository.IProductType)
			if bookingProductType.GetProductType() == repository.ProductTypeIdHotel {
				booking := firstBooking.BookingData.(*repository.Booking)
				city = strings.ToLower(booking.Hotel.City)
				country = strings.ToUpper(booking.Hotel.Country)
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdAttraction {
				booking := firstBooking.BookingData.(*repository.Booking)
				attraction, err := model.NewAttractionBookingDbFromBooking(booking)
				if err == nil {
					country = attraction.Details.ActivityDetail.CountryCode
					city = strings.ToLower(attraction.Details.ActivityDetail.DestinationName)
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdCarRental {
				booking := firstBooking.BookingData.(*repository.Booking)
				carrental, err := model.NewCarRentalBookingDbFromBooking(booking)
				if err == nil {
					country = carrental.Details.RateDetail.LocationDetails[0].Address.CountryName
					city = strings.ToLower(carrental.Details.RateDetail.LocationDetails[0].Address.CityName)
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdMultiTour {
				// booking := firstBooking.BookingData.(*repository.Booking)
				// multitour, err := model.NewMultiTourBookingDbFromBooking(booking)
				// if err == nil {
				// 	country = multitour.Details.ActivityDetail.CountryCode
				// 	city = strings.ToLower(multitour.Details.ActivityDetail.DestinationName)
				// }
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdTransfer {
				// booking := firstBooking.BookingData.(*repository.TransferBooking)
				// details := &model.TransferDetails{}
				// json.Unmarshal([]byte(booking.DetailsJson), &details)
				// transfer := details.BookingRequest.Request.Transfers[0]
				// transfer.ToDetails.
			}
		}

		destinationImage := m.DestinationImageRepository.Get(country, city, hotelImage, hotelId)
		if destinationImage != nil {
			data.DestinationImageUrl = destinationImage.DestinationImageUrl
		}
	}
	data.ItineraryId = request.ItineraryId
	data.UserId = request.UserId
	data.AgencyId = request.AgencyId
	data.FirstCheckIn = firstCheckIn
	data.LastCheckOut = lastCheckOut
	data.Total = fmt.Sprintf("%.2f", request.NewTotal)
	data.CustomerName = itinerary.Name
	data.ShowEachPrice = request.ShowEachPrice
	data.ShowDetail = request.ShowDetail
	data.ShowCancelPolicy = request.ShowCancelPolicy
	data.ShowTotalPrice = request.ShowTotalPrice
	data.ShowAgentNotes = request.ShowAgentNotes
	data.AgentNotes = request.AgentNotes
	data.AgencyLogo = request.AgencyLogo
	data.Adults = adultsCount
	data.Children = childrenCount

	data.ShowCustomerName = request.ShowCustomerName
	data.ShowAddName = request.ShowAddName
	data.ShowAddDescription = request.ShowAddDescription
	data.NoShowItineraryDate = !request.ShowItineraryDate
	data.ShowFlightDetail = request.ShowFlightDetail
	data.ShowContentForAnotherElement = request.ShowContentForAnotherElement
	data.PackageName = request.PackageName
	data.PackageDescription = request.PackageDescription
	data.PackageDescription2 = request.PackageDescription2
	data.PackageDescription3 = request.PackageDescription3
	data.HoldBooking = request.HoldBooking
	data.Flights = request.Flights
	data.AnotherElements = []*model.AnotherElementBooking{}
	for _, item := range request.AnotherElements {
		data.AnotherElements = append(data.AnotherElements, &model.AnotherElementBooking{
			Title:         item.Title,
			CheckIn:       item.CheckIn,
			Description:   item.Description,
			Picture:       item.Picture,
			ProductTypeId: 99,
		})
	}

	return data
}
