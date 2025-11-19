package action

import (
	"encoding/json"
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *TransferAction) CreateTransferBooking(request *model.TransferBookingRequest, status int) *repository.TransferBooking {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		HolidayTaxisProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	var ref model.ProductRef

	refTxt, _ := utils.DecryptText(request.Request.Ref)
	json.Unmarshal([]byte(refTxt), &ref)

	totalPrice := utils.ConvertStringToFloat32WithNormalisation(request.Request.Pricing.SalePrice)

	request.Request.Pricing.SalePrice = ref.ProviderTotal

	for _, v := range request.Request.Transfers {

		v.Saleprice = ref.ProviderTotal
	}

	providerTotal := utils.ConvertStringToFloat32WithNormalisation(ref.ProviderTotal)

	commissionPayout := flexibleCommissionProvider.CalculateUserMargin(providerTotal)
	commissionCompany := flexibleCommissionProvider.CalculateCompanyMargin(providerTotal)

	details, _ := json.Marshal(&model.TransferDetails{BookingRequest: request})

	pickupOneway, _ := time.Parse("2006-01-02T15:04:05", request.PickupOneway)
	transferBooking := &repository.TransferBooking{
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		ProfileId:          m.Context.Agency.ProfileId,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,

		ProductTypeId: repository.ProductTypeIdTransfer,

		Status: status,

		HotelId:       request.HotelId,
		ItineraryId:   request.ItineraryId,
		ItineraryCode: request.ItineraryCode,
		PickupOneway:  pickupOneway,

		//contact
		Email:     request.Request.Contact.Email,
		Title:     request.Request.Contact.Title,
		Firstname: request.Request.Contact.Firstname,
		Lastname:  request.Request.Contact.Lastname,
		Telephone: request.Request.Contact.Telephone,

		//pricing
		SalePrice:         utils.ConvertStringToFloat32WithNormalisation(ref.ProviderTotal),
		ProviderTotal:     utils.ConvertStringToFloat32WithNormalisation(ref.ProviderTotal),
		Currency:          request.Request.Pricing.Currency,
		NetPrice:          utils.ConvertStringToFloat32WithNormalisation(ref.ProviderTotal),
		TotalPrice:        totalPrice,
		GuestTotalPrice:   request.GuestTotalPrice,
		CommissionPayout:  commissionPayout,
		CommissionCompany: commissionCompany,
		TransactionFee:    utils.ConvertStringToFloat32WithNormalisation(request.Request.Pricing.TransactionFee),
		CarbonOffset:      utils.ConvertStringToFloat32WithNormalisation(request.Request.Pricing.CarbonOffset),
		OptionalExtras:    utils.ConvertStringToFloat32WithNormalisation(request.Request.Pricing.OptionalExtras),
		CreditAmount:      utils.ConvertStringToFloat32WithNormalisation(request.Request.Pricing.CreditAmount),

		//Transfers:      response.Booking.Transfers,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),

		DetailsJson: string(details),
		//TransfersStr: "{}",
	}

	return transferBooking
}

func (m *TransferAction) CreateTransfer(request *model.TransferBookingRequest, status int) {

	transferBooking := m.CreateTransferBooking(request, repository.BookingStatusNew)

	transferBooking.Status = status

	m.TransferBookingRepository.Save(transferBooking)
}
