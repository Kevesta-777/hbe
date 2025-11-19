package action

import (
	"fmt"
	utils2 "roomres/action/utils"
	"roomres/model"
	"sync"
)

func (m *HotelDetailAction) GetHotelContent(request *model.HotelDetailRequest) *model.HotelDetailResponse {
	var wg sync.WaitGroup
	var resp *model.HotelDetailResponse = nil
	var rapidHotelNotes, fees, checkInInstructions, specialCheckInInstructions string
	var hotelLoyaltyInfo *model.LoyaltyHotelInfo = nil
	var gstResponse *model.GstResponse = nil
	var paymentMethods []string = nil

	requestWithSupplierId := &HotelDetailRequestWithSupplierId{
		Request: request,
	}

	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
		utils2.GetProviderIdForMapping(request.ProviderId), request.HotelFilterId)

	if len(hotelMappings) == 0 {

		fmt.Printf("%s \n", " no mappings")
	} else {
		requestWithSupplierId.SupplierHotelId = hotelMappings[0].SupplierId
	}

	wg.Add(4)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetHotelDetail Recovered ", err)
			}
		}()

		resp = m.GetHotelDetail(request.HotelFilterId)
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("ListPaymentMethodCodes Recovered ", err)
			}
		}()

		paymentMethods = m.PaymentAction.ListPaymentMethodCodes(m.Context.Agency.Id, m.Context.User.Id)
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GenerateGstMessageByProviderAndHotel Recovered ", err)
			}
		}()

		gstResponse = m.GstAction.GenerateGstMessageByProviderAndHotel(&model.GstRequest{
			HotelId:    request.HotelFilterId,
			ProviderId: request.ProviderId,
		})
		wg.Done()
	}()

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GenerateProviderNotesNoRoomsByHotelId Recovered ", err)
			}
		}()

		rapidHotelNotes, fees, checkInInstructions, specialCheckInInstructions = m.ItineraryAction.GenerateProviderNotesNoRoomsByHotelId(request.HotelFilterId)

		wg.Done()
	}()

	wg.Wait()

	resp.HotelNotes = rapidHotelNotes
	resp.HotelFees = fees
	resp.HotelCheckInInstructions = checkInInstructions
	resp.HotelSpecialCheckInInstructions = specialCheckInInstructions

	resp.Meta = &model.Meta{
		Provider: &model.Provider{
			Id:      request.ProviderId,
			Type:    request.Type,
			Package: request.ProviderId == 5 || request.ProviderId == 19,
		},
		ProfileCurrency: m.Context.Profile.CurrencyCode,
		// AgencyConfigType: m.Context.Agency.CurrencyCode,
		PaymentMethods:   paymentMethods,
		HotelLoyaltyInfo: hotelLoyaltyInfo,
		GstInfo:          gstResponse,
	}

	return resp
}
