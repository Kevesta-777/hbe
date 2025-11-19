package directsupplier

import (
	"fmt"
	dsaction "roomres/action/directsupplier"
	"roomres/hbemodels/models"
	"roomres/model/directsupplier"
	"roomres/repository"
	"time"
)

func (m *DirectSupplierClient) MappingDirectSupplierSearchResponseToHbeResposse(response *directsupplier.SearchResponse, los int, checkIn time.Time) *models.HotelSearchResponse {
	result := &models.HotelSearchResponse{}

	if response.Items != nil {
		for _, item := range response.Items {
			cheapestRoom := m.ConvertDSRoomToHbe(item.CheapestRoom, los, checkIn)
			result.Hotels = append(result.Hotels, &models.Hotel{
				HotelId:             dsaction.DsHotelIdToHbeHotelRef(item.HotelId), //fmt.Sprintf("%d", item.HotelId),
				AllPaxNamesRequired: false,
				CheapestRoom:        cheapestRoom,
				RoomTypes: []*models.RoomType{
					cheapestRoom,
				},
				Notes:                      "",
				CheckInInstructions:        "",
				SpecialCheckInInstructions: "",
				PoliciesText:               "",
				FeesText:                   "",
				RenovationsText:            "",
				CustomTag:                  "",
				ProviderId:                 m.ProviderId, /*DirectSupplierProviderId,*/
			})
		}
	}

	return result
}

func (m *DirectSupplierClient) MappingDirectSupplierHotelResponseToHbeResposse(response *directsupplier.HotelResponse, los int, checkIn time.Time) *models.HotelSearchResponse {
	result := &models.HotelSearchResponse{}

	result.Hotels = append(result.Hotels, &models.Hotel{
		HotelId:                    dsaction.DsHotelIdToHbeHotelRef(response.Request.HotelId), //fmt.Sprintf("%d", response.Request.HotelId),
		AllPaxNamesRequired:        false,
		Notes:                      "",
		CheckInInstructions:        "",
		SpecialCheckInInstructions: "",
		PoliciesText:               "",
		FeesText:                   "",
		RenovationsText:            "",
		CustomTag:                  "",
		ProviderId:                 m.ProviderId, /*DirectSupplierProviderId,*/
	})

	for _, item := range response.Rooms {
		result.Hotels[0].RoomTypes = append(result.Hotels[0].RoomTypes, m.ConvertDSRoomToHbe(item, los, checkIn))
	}

	return result
}

func (m *DirectSupplierClient) MappingDirectSupplierRoomResponseToHbeResposse(response *directsupplier.RoomResponse, los int, checkIn time.Time) *models.HotelSearchResponse {
	result := &models.HotelSearchResponse{}

	result.Hotels = append(result.Hotels, &models.Hotel{
		HotelId:                    dsaction.DsHotelIdToHbeHotelRef(response.Request.HotelId), //fmt.Sprintf("%d", response.Request.HotelId),
		AllPaxNamesRequired:        false,
		Notes:                      "",
		CheckInInstructions:        "",
		SpecialCheckInInstructions: "",
		PoliciesText:               "",
		FeesText:                   "",
		RenovationsText:            "",
		CustomTag:                  "",
		ProviderId:                 m.ProviderId, /*DirectSupplierProviderId,*/
	})

	for _, item := range response.Rooms {
		result.Hotels[0].RoomTypes = append(result.Hotels[0].RoomTypes, m.ConvertDSRoomToHbe(item, los, checkIn))
	}

	return result
}

func (m *DirectSupplierClient) MappingDirectSupplierBookingResponseToHbeResposse(response *directsupplier.BookingResponse) *models.BookingResponse {

	bookingStatus := repository.BookingStatusNew
	if response.BookingStatus == directsupplier.BookingStatusCancelled {
		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = repository.BookingStatusCancelled
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			{Message: "Selected room was cancelled"}}

		return bookingResponse
	} else if response.BookingStatus == directsupplier.BookingStatusConfirmed {
		bookingStatus = repository.BookingStatusConfirmed
	} else if response.BookingStatus == directsupplier.BookingStatusUnavailable {
		bookingResponse := &models.BookingResponse{}

		bookingResponse.BookingStatus = repository.BookingItineraryStatusNotAvailable
		bookingResponse.ErrorMessages = []*models.ErrorMessage{
			{Message: "Selected room is not available."}}

		return bookingResponse
	}

	result := &models.BookingResponse{
		BookingStatus: bookingStatus,
		Booking: &models.Booking{
			Ref:               response.BookingConfirmationNumber,
			ItineraryId:       "",
			SupplierReference: response.BookingConfirmationNumber,
		},
	}

	return result
}

func (m *DirectSupplierClient) ConvertDSRoomToHbe(room *directsupplier.Room, los int, checkIn time.Time) *models.RoomType {
	boardTypeText := "Room Only"
	if room.Meal && room.MealName != "" {
		boardTypeText = room.MealName
	}

	cancelPolicyFullText, freeCancellationText, feeCancellationDeadline := GenerateCancellationPolicyShort(m.CommissionProvider, room.CancellationPolicy, 1, checkIn)

	return &models.RoomType{
		Rate: &models.Rate{
			Total:        float32(room.TotalRate) / 100.0,
			PerNight:     float32(room.AverageDailyRate) / 100.0,
			PerNightBase: float32(room.AverageDailyRate) / 100.0,
			// PerNight: float32(room.Rates[0].Value),
		},
		ShortRef: fmt.Sprintf("%d", room.Id),
		Ref:      room.Ref,

		Description:                room.Name,
		Nights:                     los,
		Promo:                      true,
		DetailedCancellationPolicy: GenerateCancellationPolicyItem(room),
		RoomInfo: &models.RoomInfo{
			Promotions: []*models.Promotion{{
				Code:   "",
				Name:   "Exclusive Room-Res Rate",
				Remark: "Exclusive Room-Res Rate",
			}},
		},

		Breakfast:              room.Meal,
		NonRefundable:          !room.Refundable,
		CancellationPolicy:     cancelPolicyFullText,
		FreeCancellationPolicy: freeCancellationText,
		CancellationDeadline:   feeCancellationDeadline,
		Notes:                  room.Notes,

		// NormalBeddingOccupancy int
		// ExtraBeddingOccupancy  int

		// SurchargeInfo string
		// Inclusions    string
		// Exclusions    string
		// Benefits      string

		// Taxes      []*Tax
		// Surcharges []*Surcharge

		RemainingRooms: len(room.Allotments),
		IsPackage:      0,

		BoardTypeText: boardTypeText,

		// BedTypes        []*BedType `json:"bedTypes"`
		// SelectedBedType string     `json:"selectedBedType"`

		OriginalRoomCode: fmt.Sprintf("%d", room.Id),
	}
}
