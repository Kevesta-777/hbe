package action

import (
	"encoding/json"
	"roomres/action/attraction"
	"roomres/action/email"
	"roomres/action/gst"
	"roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/hbemodels"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	// . "github.com/ahmetb/go-linq"
)

type ItineraryCustomerQuotesAction struct {
	Context          *rrcontext.Context
	HbeClient        *hbemodels.HbeClient
	HolidayTaxClient *holidaytaxis.HolidayTaxClient

	EventAction   *EventAction
	PaymentAction *PaymentAction
	TroovoAction  *TroovoAction
	GstAction     *gst.GstAction

	//CommissionProvider commissionprovider.ICommissionProvider
	MarginAction *margin.MarginAction
	EmailAction  *email.EmailAction

	LoyaltyAction              *loyalty.LoyaltyAction
	UserTransactionAction      *UserTransactionAction
	BookingAction              *BookingAction
	TransferAction             *TransferAction
	AttractionAction           *attraction.AttractionAction
	ProfileAction              *ProfileAction
	ItineraryAction            *ItineraryAction
	HotelDetailAction          *HotelDetailAction
	HotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction

	BookingRepository               repository.IBookingRepository
	BookingItineraryRepository      repository.IBookingItineraryRepository
	HotelRepository                 repository.IHotelRepository
	AgencyRepository                repository.IAgencyRepository
	UserRepository                  repository.IUserRepository
	HotelMappingRepository          repository.IHotelMappingRepository
	ProviderRepository              repository.IProviderRepository
	TransferBookingRepository       repository.ITransferBookingRepository
	ProfileRepository               repository.IProfileRepository
	AffiliateProfileRepository      repository.IAffiliateProfileRepository
	ItineraryReportRepository       repository.IItineraryReportRepository
	BookingSupplierInfoRepository   repository.IBookingSupplierInfoRepository
	AttractionBookingRepository     repository.IAttractionBookingRepository
	AttractionDestinationRepository repository.IAttractionDestinationRepository
	HotelDescriptionRepository      repository.IHotelDescriptionRepository
	ExternalHashTableRepository     repository.IExternalHashTableRepository

	ItineraryQuotaRepository repository.IItineraryQuotaRepository

	Log utils.ILog
}

func NewItineraryCustomerQuotesAction(context *rrcontext.Context) *ItineraryCustomerQuotesAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &ItineraryCustomerQuotesAction{
		Context:          context,
		HbeClient:        hbemodels.NewHbeClientWithDefaults(context),
		HolidayTaxClient: holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),

		EventAction:                NewEventAction(context),
		PaymentAction:              NewPaymentAction(context),
		TroovoAction:               NewTroovoAction(context),
		MarginAction:               margin.NewMarginAction(context),
		EmailAction:                email.NewEmailAction(context),
		LoyaltyAction:              loyalty.NewLoyaltyAction(context),
		UserTransactionAction:      NewUserTransactionAction(context),
		BookingAction:              NewBookingAction(context),
		TransferAction:             NewTransferAction(context),
		AttractionAction:           attraction.NewAttractionAction(context),
		GstAction:                  gst.NewGstAction(context),
		ProfileAction:              NewProfileAction(context),
		ItineraryAction:            NewItineraryAction(context),
		HotelDetailAction:          NewHotelDetailAction(context),
		HotelProviderContentAction: hotelprovidercontent.NewHotelProviderContentAction(context),

		BookingRepository:               context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository:      context.RepositoryFactory.CreateBookingItineraryRepository(),
		HotelRepository:                 context.RepositoryFactory.CreateHotelRepository(),
		AgencyRepository:                context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                  context.RepositoryFactory.CreateUserRepository(),
		HotelMappingRepository:          context.RepositoryFactory.CreateHotelMappingRepository(),
		ProviderRepository:              context.RepositoryFactory.CreateProviderRepository(),
		TransferBookingRepository:       context.RepositoryFactory.CreateTransferBookingRepository(),
		ProfileRepository:               context.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository:      context.RepositoryFactory.CreateAffiliateProfileRepository(),
		ItineraryReportRepository:       context.RepositoryFactory.CreateItineraryReportRepository(),
		BookingSupplierInfoRepository:   context.RepositoryFactory.CreateBookingSupplierInfoRepository(),
		AttractionBookingRepository:     context.RepositoryFactory.CreateAttractionBookingRepository(),
		AttractionDestinationRepository: context.RepositoryFactory.CreateAttractionDestinationRepository(),
		HotelDescriptionRepository:      context.RepositoryFactory.CreateHotelDescriptionRepository(),
		ExternalHashTableRepository:     context.RepositoryFactory.CreateExternalHashTableRepository(),
		ItineraryQuotaRepository:        context.RepositoryFactory.CreateItineraryQuotaRepository(),

		Log: context.Log,
	}
}

func (m *ItineraryCustomerQuotesAction) GetCustomerQuotes(request *model.RequestItineraryCustomerQuotes) (*model.ResponseItineraryCustomerQuotes, error) {
	affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

	quotes, quotesCount := m.ItineraryQuotaRepository.Search(request.Query, request.Limit, request.Offset, request.AgencyId, request.UserId, request.SearchType, !affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates)
	ret := m.MappingSearchResult(quotes, quotesCount, request)

	config := m.Context.Profile.GetVariableValueOrEmpty(repository.SocialNetworkSettingEnum)
	var socialNetworkSetting model.SocialNetworkSetting
	json.Unmarshal([]byte(config), &socialNetworkSetting)

	ret.SocialNetworkSetting = &socialNetworkSetting

	return ret, nil
}

func (m *ItineraryCustomerQuotesAction) ChangeQuota(request *model.RequestUpdateQuota) error {
	quote := m.ItineraryQuotaRepository.Get(request.QuotaId)
	quoteDetail := &model.ItineraryQuota{}
	json.Unmarshal([]byte(quote.QuotaDetailsJson), quoteDetail)
	quoteDetail.AgencyLogo = request.AgencyLogo
	detailJsonStr, _ := json.Marshal(quoteDetail)
	quote.QuotaDetailsJson = string(detailJsonStr)

	m.ItineraryQuotaRepository.Save(quote)

	return nil
}

func (m *ItineraryCustomerQuotesAction) GetItineraryStatus(status int) string {
	switch status {
	case repository.ItineraryStatusCreated:
		return "Created"
	case repository.ItineraryStatusConfirmed:
		return "Confirmed"
	case repository.ItineraryStatusNew:
		return "New"
	case repository.ItineraryStatusDeleted:
		return "Deleted"
	case repository.ItineraryStatusExpired:
		return "Expired"
	case repository.ItineraryStatusHold:
		return "Hold"
	case repository.ItineraryStatusDeferred:
		return "Deferred"
	case repository.ItineraryStatusNewDeferred:
		return "New Deferred"
	}

	return ""
}

func (m *ItineraryCustomerQuotesAction) MappingSearchResult(searchResult []*repository.ItineraryQuotaSearch, quotesCount int, request *model.RequestItineraryCustomerQuotes) *model.ResponseItineraryCustomerQuotes {
	result := &model.ResponseItineraryCustomerQuotes{
		TotalCount:   quotesCount,
		Offset:       request.Offset,
		ItemsPerPage: request.Limit,
		Quotes:       []*model.ItineraryQuoteSearchResponse{},
	}

	for _, quote := range searchResult {
		quoteDetail := &model.ItineraryQuota{}
		json.Unmarshal([]byte(quote.QuotaDetailsJson), quoteDetail)
		result.Quotes = append(result.Quotes, &model.ItineraryQuoteSearchResponse{
			Id:               quote.Id,
			Guid:             quote.Guid,
			CustomerLikes:    quote.CustomerLikes,
			CustomerViews:    quote.CustomerViews,
			ItineraryId:      quote.ItineraryId,
			ItineraryCode:    quote.Code,
			ItineraryName:    quote.ItineraryName,
			CustomerName:     quote.CustomerName,
			Total:            quote.Total,
			TotalPriceQuoted: quoteDetail.Total,
			EditInputs:       "",
			AgencyName:       quote.AgencyName,
			PackageName:      quoteDetail.PackageName,
			ItineraryStatus:  m.GetItineraryStatus(quote.ItineraryStatus),
		})
	}
	return result
}
