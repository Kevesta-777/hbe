package action

import (
	"encoding/json"
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryAction) RefreshTransferBooking(booking *repository.TransferBooking) error {

	transferAction := NewTransferAction(m.Context)

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		booking.ProfileId,
		HolidayTaxisProviderId,
		booking.AffiliateProfileId,
		booking.AgencyId,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	transferBookingDetail := &model.TransferDetails{}
	err := json.Unmarshal([]byte(booking.DetailsJson), &transferBookingDetail)
	if err != nil {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		transferAction.TransferBookingRepository.Save(booking)

		return err
	}
	request := transferBookingDetail.BookingRequest

	if request == nil {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		transferAction.TransferBookingRepository.Save(booking)

		return nil
	}

	transfer := request.Request.Transfers[0]
	fromTime := ""
	if transfer.FromDetails.Flight != nil {
		fromTime = transfer.FromDetails.Flight.ArrivalDateTime
	} else if transfer.FromDetails.Cruise != nil {
		fromTime = transfer.FromDetails.Cruise.ArrivalDateTime

		if transfer.ToDetails.Flight != nil {

			fromTime = transfer.ToDetails.Flight.DepartureDateTime
		}

	} else {

		if transfer.ToDetails.Flight != nil {

			fromTime = transfer.ToDetails.Flight.DepartureDateTime

		} else if transfer.ToDetails.Cruise != nil {

			fromTime = transfer.ToDetails.Cruise.DepartureDateTime
		}

		//fromTime = transfer.FromDetails.Accommodation.PickupDateTime
	}

	ToCode2 := ""
	FromCode2 := ""
	if transfer.FromDetails.CodeType == "PRT" {
		transferDestination := m.TransferDestinationRepository.GetTransferResortByAirportCode(transfer.FromDetails.Code)
		if transferDestination != nil {
			FromCode2 = transferDestination.Code
		}
		//fetch code2 from destination
		transferDestination = m.TransferDestinationRepository.GetTransferDestinationByGeoCode(transfer.ToDetails.Code, transfer.ToDetails.CodeType)
		if transferDestination != nil {
			ToCode2 = transferDestination.Code
		}
	}

	transferSearchRequest := &model.TransferSearchRequest{
		FromType:   transfer.FromDetails.CodeType,
		FromCode:   transfer.FromDetails.Code,
		ToType:     transfer.ToDetails.CodeType,
		ToCode:     transfer.ToDetails.Code,
		ToCode2:    ToCode2,
		FromCode2:  FromCode2,
		TravelTime: fromTime,
		Adults:     transfer.NoAdults,
		Children:   transfer.NoChildren,
		Infants:    transfer.NoInfants,
		IsReturn:   false,
	}

	searchResponse := transferAction.SearchTransfer(transferSearchRequest)

	if searchResponse == nil || searchResponse.Travelling == nil || searchResponse.Travelling.Products == nil {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		transferAction.TransferBookingRepository.Save(booking)

		return nil
	}

	products := searchResponse.Travelling.Products
	productId := transfer.ProductId

	//find a product

	var product *model.Product = nil
	for _, prod := range products {
		if prod.General.ProductId == productId {
			product = prod
			break
		}
	}
	if product == nil {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable
		transferAction.TransferBookingRepository.Save(booking)

		return nil
	}

	var ref model.ProductRef
	refTxt, _ := utils.DecryptText(product.ProductRef)
	json.Unmarshal([]byte(refTxt), &ref)

	//check if there exists update
	if utils.ConvertStringToFloat32WithNormalisation(ref.ProviderTotal) != booking.ProviderTotal {
		//update prices

		booking.ProviderTotal = utils.ConvertStringToFloat32WithNormalisation(ref.ProviderTotal)

		booking.TotalPrice = utils.ConvertStringToFloat32WithNormalisation(product.Pricing.Price)
		booking.CarbonOffset = utils.ConvertStringToFloat32WithNormalisation(product.Pricing.CarbonOffset)

		commissionPayout := flexibleCommissionProvider.CalculateUserMargin(booking.ProviderTotal)
		commissionCompany := flexibleCommissionProvider.CalculateCompanyMargin(booking.ProviderTotal)

		booking.CommissionPayout = commissionPayout
		booking.CommissionCompany = commissionCompany

		//update detailed json
		request.Request.Pricing.SalePrice = ref.ProviderTotal
		request.Request.Ref = product.ProductRef
		transfer.Saleprice = ref.ProviderTotal

		detailStr, _ := json.Marshal(transferBookingDetail)
		booking.DetailsJson = string(detailStr)

		transferAction.TransferBookingRepository.Save(booking)
	}

	return nil
}
