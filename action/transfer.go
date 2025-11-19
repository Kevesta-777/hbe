package action

import (
	"encoding/json"
	"fmt"
	"roomres/action/auth"
	"roomres/action/autocomplete"
	"roomres/action/email"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/hbemodels/commissionprovider"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"
	"sort"
	"strconv"
	"time"

	"roomres/repository"
)

const (
	HolidayTaxisProviderId int = 16
)

type TransferAction struct {
	Context *rrcontext.Context

	TransferDestinationRepository repository.ITransferDestinationRepository
	TransferRepository            repository.ITransferRepository
	TransferBookingRepository     repository.ITransferBookingRepository
	TransferBookingRepositoryBase *repository.TransferBookingRepository
	CountryRepository             repository.ICountryRepository
	AirportRepository             repository.IAirportRepository
	HolidayTaxClient              *holidaytaxis.HolidayTaxClient
	AuthAction                    *auth.AuthAction
	EmailAction                   *email.EmailAction
	MarginAction                  *margin.MarginAction
	ItineraryAction               *ItineraryAction
	EventAction                   *EventAction
	AutocompleteAction            *autocomplete.AutocompleteAction
	LoyaltyAction                 *loyalty.LoyaltyAction
}

func NewTransferAction(context *rrcontext.Context) *TransferAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &TransferAction{
		Context:                       context,
		TransferDestinationRepository: context.RepositoryFactory.CreateTransferDestinationRepository(),
		TransferBookingRepository:     context.RepositoryFactory.CreateTransferBookingRepository(),
		CountryRepository:             context.RepositoryFactory.CreateCountryRepository(),
		AirportRepository:             context.RepositoryFactory.CreateAirportRepository(),
		AuthAction:                    auth.NewAuthAction(context),
		EmailAction:                   email.NewEmailAction(context),
		MarginAction:                  margin.NewMarginAction(context),
		EventAction:                   NewEventAction(context),
		AutocompleteAction:            autocomplete.NewAutocompleteAction(context),
		LoyaltyAction:                 loyalty.NewLoyaltyAction(context),
		HolidayTaxClient:              holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),
	}
}

func (m *TransferAction) SearchTransferDestination(query string) []*repository.TransferDestination {

	return m.TransferDestinationRepository.Search(query)
}

func (m *TransferAction) CanHoldTransfer(tripTimeStr string) bool {
	if tripTimeStr == "" {
		return false
	}
	tripTime := utils.ConvertStringToTimeWithFormat(tripTimeStr, "2006-01-02T15:04:05")
	cancelDeadline := m.TransferBookingRepositoryBase.GenerateCancelDeadline(tripTime)

	return m.ItineraryAction.AllowBookHoldNull(utils.NullTime{
		Time:  cancelDeadline,
		Valid: true,
	})
}

func (m *TransferAction) SearchTransfer(request *model.TransferSearchRequest) *model.TransferSearchResponse {

	if !m.Context.CheckBookingTresholdBookDateString(request.TravelTime) {

		return &model.TransferSearchResponse{Travelling: &model.Travelling{Products: []*model.Product{}}}
	}

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Profile.Id,
		HolidayTaxisProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	ToCode2 := ""
	FromCode2 := ""
	if request.FromType == "PRT" {
		transferDestination := m.TransferDestinationRepository.GetTransferResortByAirportCode(request.FromCode)
		if transferDestination != nil {
			FromCode2 = transferDestination.Code
		}
		//fetch code2 from destination
		transferDestination = m.TransferDestinationRepository.GetTransferDestinationByGeoCode(request.ToCode, request.ToType)
		if transferDestination != nil {
			ToCode2 = transferDestination.Code
		}
	}

	request.FromCode2 = FromCode2
	request.ToCode2 = ToCode2

	//search transfer logic
	searchResponse := m.HolidayTaxClient.SearchRequest(request)
	if searchResponse != nil {
		for _, p := range searchResponse.Travelling.Products {

			providerTotal := utils.ConvertStringToFloat32WithNormalisation(p.Pricing.Price)

			productRef := &model.ProductRef{
				ProviderTotal: p.Pricing.Price,
			}

			sellPrice := flexibleCommissionProvider.CalculateSellRate(providerTotal)

			p.Pricing.Price = fmt.Sprintf("%.2f", sellPrice)

			ref, _ := json.Marshal(productRef)
			p.ProductRef, _ = utils.EncryptText(string(ref))
		}

		searchResponse.Search.CancelPolicy = m.TransferBookingRepository.GenerateCancellationPolicyText(utils.ConvertISOStringToDate(request.TravelTime))
		searchResponse.Search.AllowBookHold = m.CanHoldTransfer(request.TravelTime)
	}
	m.ApplyLoyaltyToTransferSearch(searchResponse)
	return searchResponse
}

func (m *TransferAction) ApplyLoyaltyToTransferSearch(request *model.TransferSearchResponse) *model.TransferSearchResponse {
	earningContext := m.LoyaltyAction.EarningContextFromRRContext(m.Context)
	if request == nil {
		return request
	}
	for _, p := range request.Travelling.Products {
		cost, _ := strconv.ParseFloat(p.Pricing.Price, 32)
		earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
			HotelId:        repository.HotelId_Transfer,
			ProviderId:     HolidayTaxisProviderId,
			AutocompleteId: 0,
			BookingAmount:  float32(cost),
			Tag:            "",
		})
	}
	//earningContext.Items =
	loyaltyInfo := m.LoyaltyAction.GetHotelLoyaltyInfo(
		&model.LoyaltyHotelRequest{
			Context: earningContext,
		})
	fmt.Println(loyaltyInfo)

	for i, _ := range request.Travelling.Products {
		request.Travelling.Products[i].Pricing.LoyaltyPoints = loyaltyInfo.Items[i].LoyaltyPoints
		request.Travelling.Products[i].Pricing.PromotionMessage = loyaltyInfo.Items[i].PromotionMessage
	}

	return request
}

func (m *TransferAction) MakeCoupon(request *model.TransferCouponRequest) *model.Coupon {
	// make coupon transfer logic
	coupon := m.EmailAction.GenerateCustomerTransferCoupon(request.BookingId)
	return coupon
}

func (m *TransferAction) UpdateBooking(request *model.TransferBookingUpdateRequest) *model.TransferBookingResponse {
	//search transfer logic
	response, _ := m.HolidayTaxClient.UpdateBooking(request)
	return response
}

func (m *TransferAction) GetBooking(request *model.GetTransferBookingRequest) *model.TransferBookingResponse {
	response, _ := m.HolidayTaxClient.GetBooking(request.BookingId)
	return response
}

func (m *TransferAction) GetAllRoutes(request *model.GetAllRoutesRequest) *model.GetAllRoutesResponse {
	results := m.HolidayTaxClient.GetAllRoutes(request)
	return results
}

func (m *TransferAction) GetAllCountries() []*repository.Country {
	results := m.CountryRepository.List()

	sort.Slice(results, func(i, j int) bool {

		countryI := results[i]
		countryJ := results[j]

		if countryI.SortIndex == countryJ.SortIndex {
			return countryI.Name < countryJ.Name
		}

		return countryI.SortIndex > countryJ.SortIndex
	})

	return results
}

func (m *TransferAction) GetAirportsByCountry(countryCode string) []*repository.Airport {
	results := m.AirportRepository.ListByCountry(countryCode)

	sort.Slice(results, func(i, j int) bool {

		airportI := results[i]
		airportJ := results[j]

		if airportI.SortIndex == airportJ.SortIndex {

			return airportI.AirportName < airportJ.AirportName
		}

		return airportI.SortIndex > airportJ.SortIndex
	})

	return results
}

func (m *TransferAction) GetAirport(airportCode string) *repository.Airport {
	result := m.AirportRepository.Get(airportCode)
	return result
}

func (m *TransferAction) GetPickupLocations(request *model.GetLocationRequest) (*model.GetLocationResponse, error) {

	return m.HolidayTaxClient.GetPickupLocationByHolidayTaxis(request)
}

func (m *TransferAction) GetDropoffLocations(request *model.GetLocationRequest) (*model.GetLocationResponse, error) {

	return m.HolidayTaxClient.GetDropoffLocationByHolidayTaxis(request)
}

func (m *TransferAction) GetPickupLocations2(request *model.GetLocationRequest2) []*repository.TransferDestination2 {

	adjustedQuery := m.AutocompleteAction.AdjustSearchText(request.Query)

	return m.TransferDestinationRepository.GetPickupLocations(adjustedQuery, request.PickupLocation)
}

func (m *TransferAction) GetDropoffLocations2(request *model.GetLocationRequest2) []*repository.TransferDestination2 {

	adjustedQuery := m.AutocompleteAction.AdjustSearchText(request.Query)

	return m.TransferDestinationRepository.GetDropoffLocations(adjustedQuery, request.PickupLocation)
}

func (m *TransferAction) MakeBooking(request *model.TransferBookingRequest) *model.TransferBookingResult {
	//search transfer logic
	response, err := m.HolidayTaxClient.MakeBooking(request)

	if err != nil {
		return &model.TransferBookingResult{
			Error: "Booking failed",
		}
	}

	//transferStr, _ := json.Marshal(response.Booking.Transfers)
	detailsStr, _ := json.Marshal(&model.TransferDetails{BookingRequest: request})

	//save booking data
	bookingData := &repository.TransferBooking{
		AgencyId: m.Context.Agency.Id,
		UserId:   m.Context.User.Id,
		Status:   5, //confirm
		HotelId:  request.HotelId,
		//general
		BookingReference: response.Booking.General.BookingReference,
		OrderReference:   response.Booking.General.OrderReference,
		NoTransfers:      response.Booking.General.NoTransfers,
		PaymentType:      response.Booking.General.PaymentType,
		DateEntered:      utils.ConvertISOStringToDate(response.Booking.General.DateEntered),
		PdfVoucher:       response.Booking.General.PdfVoucher,
		HtmlVoucher:      response.Booking.General.HtmlVoucher,
		Agency:           response.Booking.General.Agency,
		Clerk:            response.Booking.General.Clerk,

		//contact
		Email:     response.Booking.Contact.Email,
		Title:     response.Booking.Contact.Title,
		Firstname: response.Booking.Contact.Firstname,
		Lastname:  response.Booking.Contact.Lastname,
		Telephone: response.Booking.Contact.Telephone,

		//pricing
		SalePrice:      utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.SalePrice),
		Currency:       response.Booking.Pricing.Currency,
		NetPrice:       utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.NetPrice),
		TotalPrice:     utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.TotalPrice),
		TransactionFee: utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.TransactionFee),
		CarbonOffset:   utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.CarbonOffset),
		OptionalExtras: utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.OptionalExtras),
		CreditAmount:   utils.ConvertStringToFloat32WithNormalisation(response.Booking.Pricing.CreditAmount),
		//TransfersStr:   string(transferStr),
		//Transfers:      response.Booking.Transfers,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),

		DetailsJson:        string(detailsStr),
		ProfileId:          m.Context.Agency.ProfileId,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
	}

	return &model.TransferBookingResult{
		TransferBooking: m.TransferBookingRepository.Save(bookingData),
		Transfers:       response.Booking.Transfers,
	}
}
