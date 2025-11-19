package attraction

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *AttractionAction) CreateAttractionBooking(request *model.AttractionBookingRequest, status int) *repository.Booking {

	user := m.UserRepository.Get(request.UserId)
	agency := m.AgencyRepository.Get(request.AgencyId)

	totalPrice := request.Total
	guestTotalPrice := request.GuestTotalPrice

	details := &model.AttractionDetails{BookingRequest: request}
	from, _ := time.Parse("2006-01-02", request.From)
	to, _ := time.Parse("2006-01-02", request.To)

	currentUtcTime := time.Now().UTC()

	attractionBooking := &repository.Booking{

		AgencyId:           request.AgencyId,
		UserId:             request.UserId,
		ProfileId:          agency.ProfileId,
		AffiliateProfileId: agency.AffiliateProfileId,
		ProviderId:         AttractionProviderId,
		ProductTypeId:      repository.ProductTypeIdAttraction,

		Status: status,

		ItineraryId:        request.ItineraryId,
		BookingGroupCode:   request.BookingGroupCode,
		ProviderBookingRef: "",

		HotelId:  repository.HotelId_Attraction, //263088, // dummy hotel id
		RoomType: "attraction",

		Email:        user.Email,
		CustomerName: fmt.Sprintf("%s %s", request.Paxes[0].Firstname, request.Paxes[0].Lastname),

		CheckIn:  from,
		CheckOut: to,

		Total:           totalPrice,
		GuestTotalPrice: guestTotalPrice,

		HotelExternalCode: request.HotelExternalCode,

		SpecialRequest: "",

		BookingDetails: &repository.BookingDetails{},

		CreatedAt: currentUtcTime,
		UpdatedAt: currentUtcTime,
	}

	bookingDb := &model.AttractionBookingDb{Booking: attractionBooking, Details: details}

	err := bookingDb.UpdateAttractionDetailsBookingData()

	if err != nil {
		fmt.Printf("bookingDb.UpdateAttractionDetailsBookingData error %s \n", err)
	}

	return bookingDb.Booking
}

func (m *AttractionAction) CreateAttraction(request *model.AttractionBookingRequest, status int) {

	attractionBooking := m.CreateAttractionBooking(request, repository.BookingStatusNew)

	attractionBooking.Status = status

	m.BookingRepository.Save(attractionBooking)
}

/*

func (m *AttractionAction) CreateAttractionBooking_old(request *model.AttractionBookingRequest, status int) *repository.AttractionBooking {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		AttractionProviderId,
		m.Context.Agency.ProfileId,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	//get activity detail

	var ref model.ProductRef

	totalPrice := request.Total

	commissionPayout := flexibleCommissionProvider.CalculateUserMargin(totalPrice)
	commissionCompany := flexibleCommissionProvider.CalculateCompanyMargin(totalPrice)

	details, _ := json.Marshal(&model.AttractionDetails{BookingRequest: request})
	from, _ := time.Parse("2006-01-02", request.From)
	to, _ := time.Parse("2006-01-02", request.To)
	attractionBooking := &repository.AttractionBooking{
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		ProfileId:          m.Context.Agency.ProfileId,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,

		Status: status,
		From:   from,
		To:     to,

		ItineraryId:   request.ItineraryId,
		ItineraryCode: request.ItineraryCode,

		//contact
		Email:     request.Email,
		Title:     request.Title,
		Firstname: request.Paxes[0].Firstname,
		Lastname:  request.Paxes[0].Lastname,
		Telephone: request.Phone,

		//pricing
		SalePrice:         utils.ConvertStringToFloat32(ref.ProviderTotal),
		ProviderTotal:     utils.ConvertStringToFloat32(ref.ProviderTotal),
		Currency:          request.Currency,
		NetPrice:          utils.ConvertStringToFloat32(ref.ProviderTotal),
		TotalPrice:        totalPrice,
		CommissionPayout:  commissionPayout,
		CommissionCompany: commissionCompany,

		//Attractions:      response.Booking.Attractions,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),

		DetailsJson: string(details),
		//AttractionsStr: "{}",
	}

	return attractionBooking
}

func (m *AttractionAction) CreateAttraction_old(request *model.AttractionBookingRequest, status int) {

	attractionBooking := m.CreateAttractionBooking(request, repository.BookingStatusNew)

	attractionBooking.Status = status
	m.AttractionBookingRepository.Save(attractionBooking)
}

*/
