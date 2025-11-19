package gst

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type GstAction struct {
	Context *rrcontext.Context

	HotelRepository   repository.IHotelRepository
	BookingRepository repository.IBookingRepository
}

func NewGstAction(context *rrcontext.Context) *GstAction {
	return &GstAction{
		Context: context,

		HotelRepository:   context.RepositoryFactory.CreateHotelRepository(),
		BookingRepository: context.RepositoryFactory.CreateBookingRepository(),
	}
}

func (m *GstAction) GetGst(providerId int, hotelCountryCode string) *model.Gst {

	providerCountryGst := m.GetProviderCountryGstByProviderAndCountryCode(providerId, hotelCountryCode)

	if providerCountryGst != nil {

		return &model.Gst{
			GstType:  providerCountryGst.GstType,
			GstValue: providerCountryGst.GstValue,
		}
	}

	return &model.Gst{GstType: repository.GstTypeIgnoreEnum}
}

func (m *GstAction) GetProviderCountryGstByProviderAndCountryCode(providerId int, countryCode string) *repository.ProviderCountryGst {

	for _, v := range m.Context.ProviderCountryGsts {

		if v.ProviderId == providerId && utils.StringsEqualIgnoreCase(countryCode, v.CountryCode) {

			return v
		}
	}

	return nil
}

func (m *GstAction) GenerateGstMessage(gstType int, gstValue float32, profileId int) (bool, string) {

	if profileId == repository.ProfileIdIN {
		return false, ""
	}

	if gstType == repository.GstTypeGstEnum {

		return true, fmt.Sprintf("This price is inclusive of %.0f%% GST<br />ABN 24 610 780 320", gstValue)

	} else if gstType == repository.GstTypeNoGstEnum {
		currencySign := utils.GetCurrencySignFromCurrencyCode(repository.GetProfileCurrencyCode(profileId))
		return true, fmt.Sprintf("This booking is GST-free. The price includes %s0.00 of GST", currencySign)
	}

	return false, ""
}

func (m *GstAction) GetGstByProviderAndHotel(providerId, hotelId int) (gstType int, gstValue float32) {

	var providerCountryGst *repository.ProviderCountryGst

	hotel := m.HotelRepository.Get(hotelId)

	if hotel != nil {

		providerCountryGst = m.GetProviderCountryGstByProviderAndCountryCode(providerId, hotel.Country)

		if providerCountryGst == nil {

			providerCountryGst = m.GetProviderCountryGstByProviderAndCountryCode(providerId, "")
		}
	}

	if providerCountryGst == nil {

		providerCountryGst = &repository.ProviderCountryGst{
			GstType: repository.GstTypeNoGstEnum,
		}
	}

	return providerCountryGst.GstType, providerCountryGst.GstValue
}

func (m *GstAction) GenerateGstMessageByProviderAndHotel(request *model.GstRequest) *model.GstResponse {

	response := &model.GstResponse{}
	gstType, gstValue := m.GetGstByProviderAndHotel(request.ProviderId, request.HotelId)
	response.DisplayGstMessage, response.GstMessage = m.GenerateGstMessage(gstType, gstValue, m.Context.Profile.Id)

	return response
}

func (m *GstAction) GenerateGstMessageByBooking(request *model.GstBookingRequest) *model.GstResponse {

	var booking = m.BookingRepository.GetBookingGst(request.BookingId)

	response := &model.GstResponse{}

	if booking != nil {
		response.DisplayGstMessage, response.GstMessage = m.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)
	}

	return response
}
