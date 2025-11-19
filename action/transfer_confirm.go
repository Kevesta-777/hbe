package action

import (
	"encoding/json"
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *TransferAction) ConfirmTransfer(transferBooking *repository.TransferBooking) *model.TransferBookingResult {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		transferBooking.ProfileId,
		HolidayTaxisProviderId,
		transferBooking.AffiliateProfileId,
		transferBooking.AgencyId,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	var details *model.TransferDetails

	json.Unmarshal([]byte(transferBooking.DetailsJson), &details)

	bookingRequest := details.BookingRequest
	transfer := bookingRequest.Request.Transfers[0]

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

	transfer.FromDetails.Code2 = FromCode2
	transfer.ToDetails.Code2 = ToCode2

	//search transfer logic
	response, error := m.HolidayTaxClient.MakeBooking(bookingRequest)

	if error != nil {
		return &model.TransferBookingResult{
			Error: "Booking failed",
		}
	}

	if response.Error != nil {
		return &model.TransferBookingResult{
			Error: "Booking failed",
		}
	}

	//transferStr, _ := json.Marshal(response.Booking.Transfers)

	transferBooking.BookingReference = response.Booking.General.BookingReference
	transferBooking.OrderReference = response.Booking.General.OrderReference
	transferBooking.NoTransfers = response.Booking.General.NoTransfers
	transferBooking.PaymentType = response.Booking.General.PaymentType
	transferBooking.DateEntered = utils.ConvertISOStringToDate(response.Booking.General.DateEntered)
	transferBooking.PdfVoucher = response.Booking.General.PdfVoucher
	transferBooking.HtmlVoucher = response.Booking.General.HtmlVoucher
	transferBooking.Agency = response.Booking.General.Agency
	transferBooking.Clerk = response.Booking.General.Clerk

	transferBooking.Email = response.Booking.Contact.Email
	transferBooking.Title = response.Booking.Contact.Title
	transferBooking.Firstname = response.Booking.Contact.Firstname
	transferBooking.Lastname = response.Booking.Contact.Lastname
	transferBooking.Telephone = response.Booking.Contact.Telephone

	transferBooking.ProviderTotal = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.SalePrice)
	transferBooking.SalePrice = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.SalePrice)
	transferBooking.Currency = response.Booking.Pricing.Currency
	if response.Booking.Pricing.NetPrice != "" {
		transferBooking.NetPrice = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.NetPrice)
	} else {
		transferBooking.NetPrice = transferBooking.SalePrice
	}
	if response.Booking.Pricing.TotalPrice != "" {
		transferBooking.TotalPrice = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.TotalPrice)
	} else {
		transferBooking.TotalPrice = transferBooking.SalePrice
	}

	transferBooking.TotalPrice = flexibleCommissionProvider.CalculateSellRate(transferBooking.TotalPrice)

	commissionPayout := flexibleCommissionProvider.CalculateUserMargin(transferBooking.ProviderTotal)
	commissionCompany := flexibleCommissionProvider.CalculateCompanyMargin(transferBooking.ProviderTotal)

	transferBooking.CommissionPayout = commissionPayout
	transferBooking.CommissionCompany = commissionCompany

	transferBooking.TransactionFee = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.TransactionFee)
	transferBooking.CarbonOffset = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.CarbonOffset)
	transferBooking.OptionalExtras = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.OptionalExtras)
	transferBooking.CreditAmount = utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.CreditAmount)

	transferBookingDetail := &model.TransferDetails{}
	json.Unmarshal([]byte(transferBooking.DetailsJson), &transferBookingDetail)
	transferBookingDetail.BookingRequest.Response = &model.BookingRequestBody{}
	transferBookingDetail.BookingRequest.Response.General = response.Booking.General
	transferBookingDetail.BookingRequest.Response.Contact = response.Booking.Contact
	transferBookingDetail.BookingRequest.Response.Pricing = response.Booking.Pricing
	transferBookingDetail.BookingRequest.Response.Transfers = response.Booking.Transfers
	detailsJson, _ := json.Marshal(transferBookingDetail)
	transferBooking.DetailsJson = string(detailsJson)

	transferBooking.UpdatedAt = time.Now().UTC()

	return &model.TransferBookingResult{
		TransferBooking: transferBooking,
		Transfers:       response.Booking.Transfers,
	}
}
