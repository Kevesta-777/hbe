package getaroom

import (
	"encoding/json"
	"fmt"
	. "github.com/ahmetb/go-linq"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/utils"
	roomresutils "roomres/utils"
	"strconv"
)

func GetBoardType(roomStay *RoomStay) (bool, string) {

	for _, valueAdd := range roomStay.ValueAdds {

		if _, ok := BoardTypeValueAdds[valueAdd.Code]; ok {
			return true, valueAdd.Name
		}
	}

	return false, "Room Only"
}

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest, searchRequest *SearchRequest, setting *GetaroomSettings) {

	searchRequest.CheckIn = hotelSearchRequest.CheckIn
	searchRequest.CheckOut = hotelSearchRequest.CheckOut
	searchRequest.PropertyIds = hotelSearchRequest.HotelIds
	occupancyStr := MakeOccupancyString(hotelSearchRequest)
	searchRequest.Occupancy = occupancyStr
	searchRequest.RoomId = ""
}

func makeBookingRequest(hbeBookingRequest *models.BookingRequest) *BookingRequest {

	return nil
}

func SplitBatchSearchRequests(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	batches = append(batches, SplitBatchSearchRequest(searchRequest, maxBatchSize)...)

	return batches
}

func SplitBatchSearchRequest(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	var counter int = 0
	for counter < len(searchRequest.PropertyIds) {

		batch := searchRequest.Clone()

		var batchSize int = maxBatchSize
		if counter+batchSize > len(searchRequest.PropertyIds) {

			batchSize = len(searchRequest.PropertyIds) - counter
		}

		batch.PropertyIds = searchRequest.PropertyIds[counter : counter+batchSize]

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}

func (m *GetaroomClient) mapping_hotel_to_hbe(
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelItem *Hotel,
	hbeHotel *models.Hotel,
	repositoryFactory *repository.RepositoryFactory,
) {
	if m.Log == nil {
		m.Log = utils.CreateRootLogScope()
	}
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	// getaroom hotel to hbe hotel...
	hbeHotel.HotelId = "gtr_" + hotelItem.PropertyId
	hbeRoomTypes := []*models.RoomType{}

	var roomIndex = 1
	//fmt.Printf("\nlength of hotelItem.RoomStays----->%d\n", len(hotelItem.RoomStays))
	for _, RoomStay := range hotelItem.RoomStays {

		/*
		if _, ok := IncludedRatePlanTypes[RoomStay.RatePlanType]; !ok {
			continue
		}

		 */

		hbeRoomType := &models.RoomType{}
		hbeRoomType.Description = RoomStay.Room.Name

		hbeRoomType.ShortRef = strconv.Itoa(roomIndex) //RoomStay.RatePlanCode
		roomIndex++

		hbeRoomType.Ref = RefMake(RoomStay)

		hbeRoomType.CancellationPolicy = RoomStay.CancellationPolicy
		hbeRoomType.NonRefundable = !RoomStay.Refundable
		hbeRoomType.Nights = hbeHotelSearchRequest.GetLos()
		rate := &models.Rate{}

		//rate.SurchargeTotal = RoomStay.BookingPricing.Taxes + RoomStay.BookingPricing.Fees
		rate.Total = RoomStay.BookingPricing.Total

		if hbeRoomType.Nights > 0 {
			rate.PerNight = rate.Total / (float32(hbeRoomType.Nights) * float32(len(hbeHotelSearchRequest.RequestedRooms)))
		}

		rate.NightlyRateTotal = rate.PerNight * float32(hbeRoomType.Nights)

		rate.PerNightBase = (rate.Total - (RoomStay.BookingPricing.Taxes + RoomStay.BookingPricing.Fees)) / (float32(hbeRoomType.Nights) * float32(len(hbeHotelSearchRequest.RequestedRooms)))

		hbeRoomType.Rate = rate
		tax := &models.Tax{
			Type:   "TaxAndService",
			Name:   "Tax Recovery Charges & Service Fees",
			Amount: m.CommissionProvider.CalculateSellRate(RoomStay.BookingPricing.Taxes + RoomStay.BookingPricing.Fees),
		}
		taxes := []*models.Tax{}
		taxes = append(taxes, tax)
		hbeRoomType.Taxes = taxes

		for _, fee := range RoomStay.FeesCollectedAtProperty {

			hbeRoomType.Surcharges = append(hbeRoomType.Surcharges, &models.Surcharge{
				Type:   "PropertyFee",
				Amount: fee.Total,
				Name:   fmt.Sprintf("%s (%s)", fee.Name, fee.Currency),
			})
		}

		finalTotal := m.CommissionProvider.CalculateSellRate(hbeRoomType.Rate.Total)
		if hbeHotelSearchRequest.Details {
			hbeRoomType.NonRefundable, hbeRoomType.CancellationPolicy, hbeRoomType.FreeCancellationPolicy, hbeRoomType.CancellationDeadline = m.GenerateCancellationPolicyShort(RoomStay, len(hbeHotelSearchRequest.RequestedRooms), finalTotal, hbeHotelSearchRequest.CheckIn, hbeRoomType)
			hbeRoomType.Breakfast, hbeRoomType.BoardTypeText = GetBoardType(RoomStay)
		}
		hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
	}

	From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.Total
	}).ToSlice(&hbeHotel.RoomTypes)

	if len(hbeHotel.RoomTypes) > 0 {
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]
	}
	if hbeHotelSearchRequest.Details == false {
		hbeHotel.RoomTypes = nil
	}
	// var found *hbecommon.RoomType
	focusedRoomTypes := []*models.RoomType{}
	if hbeHotelSearchRequest.Details == true && hbeHotelSearchRequest.SpecificRoomRefs != nil {

		for _, roomType := range hbeHotel.RoomTypes {
			for _, roomRef := range hbeHotelSearchRequest.SpecificRoomRefs {
				type RoomReference struct {
					RoomId       string
					RatePlanCode string
				}
				var roomReference RoomReference
				error := json.Unmarshal([]byte(roomRef), &roomReference)
				if error != nil {
					logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" mapping_hotel_to_hbe - error", error.Error())
				}
				// Every room is distinguished  by rateplan code and room id
				// RoomTypeElementTest,_ := json.Marshal(roomType)
				// if (roomType.ShortRef == roomReference.RatePlanCode && roomType.Ref == roomReference.RatePlanCode ){
				if roomType.Ref == roomRef {
					focusedRoomTypes = append(focusedRoomTypes, roomType)
				}
			}
			hbeHotel.RoomTypes = focusedRoomTypes
		}
	}
}

func (m *GetaroomClient) mapping_searchresponse_to_hbe(
	hotels []*Hotel,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	repositoryFactory *repository.RepositoryFactory,
) {
	for _, hotelItem := range hotels {
		hbeHotel := &models.Hotel{}
		m.mapping_hotel_to_hbe(
			hbeHotelSearchRequest,
			hotelItem,
			hbeHotel,
			repositoryFactory,
		)
		// hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}

}
