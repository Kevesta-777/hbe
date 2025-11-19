package action

import (
	"net/http"
	"roomres/action"
	strategy2 "roomres/action/strategy"
	"roomres/api/controller/auth"
	"roomres/constants"
	"roomres/hbemodels"
	model "roomres/model/externalapi"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type ExternalAPIAction struct {
	Context *rrcontext.Context

	HotelDetailAction          *action.HotelDetailAction
	HbeClient                  *hbemodels.HbeClient
	StrategyAction             *strategy2.StrategyAction
	ProviderInventoryAction    *action.ProviderInventoryAction
	UserRepository             repository.IUserRepository
	AgencyRepository           repository.IAgencyRepository
	AgencyInviteCodeRepository repository.IAgencyInviteCodeRepository
	PasswordResetRepository    repository.IPasswordResetRepository
	MfaRepository              repository.IMfaRepository
	HotelMappingRepository     repository.IHotelMappingRepository
	AffiliateProfileRepository repository.IAffiliateProfileRepository
	ExternalAPIRepository      repository.IExternalAPIRepository
	BookingRepository          repository.IBookingRepository
	ProviderRepository         repository.IProviderRepository
	HotelRepository            repository.IHotelRepository
}

func NewExternalAPIAction(context *rrcontext.Context) *ExternalAPIAction {
	return &ExternalAPIAction{
		Context: context,

		HotelDetailAction:          action.NewHotelDetailAction(context),
		HbeClient:                  hbemodels.NewHbeClientWithDefaults(context),
		UserRepository:             context.RepositoryFactory.CreateUserRepository(),
		ProviderInventoryAction:    action.NewProviderInventoryAction(context),
		AgencyRepository:           context.RepositoryFactory.CreateAgencyRepository(),
		AgencyInviteCodeRepository: context.RepositoryFactory.CreateAgencyInviteCodeRepository(),
		PasswordResetRepository:    context.RepositoryFactory.CreatePasswordResetRepository(),
		HotelMappingRepository:     context.RepositoryFactory.CreateHotelMappingRepository(),
		MfaRepository:              context.RepositoryFactory.CreateMfaRepository(),
		ProviderRepository:         context.RepositoryFactory.CreateProviderRepository(),
		AffiliateProfileRepository: context.RepositoryFactory.CreateAffiliateProfileRepository(),
		BookingRepository:          context.RepositoryFactory.CreateBookingRepository(),
		ExternalAPIRepository:      context.RepositoryFactory.CreateExternalAPIRepository(),
		HotelRepository:            context.RepositoryFactory.CreateHotelRepository(),
	}
}

func (m *ExternalAPIAction) APILogin(request *model.ExternalAPIAuthRequest, authKey string) *model.ExternalAPIAuthResponse {

	response := &model.ExternalAPIAuthResponse{}
	request.Email = strings.TrimSpace(strings.ToLower(request.Email))

	users := m.UserRepository.ListByUserName(request.Email)
	if len(users) == 0 {
		response.Error = &model.ExternalAPIAuthError{
			Status:     400,
			StatusText: "Username or password is wrong",
		}

		return response
	}

	user := m.UserRepository.Get(users[0].Id)
	agency := m.AgencyRepository.Get(user.AgencyId)

	if user.Status != repository.USER_STATUS_ACTIVE || agency.Status != repository.AGENCY_STATUS_APPROVED {
		response.Error = &model.ExternalAPIAuthError{
			Status:     400,
			StatusText: "Agent account is not active.",
		}

		return response
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password))
	if err != nil {
		response.Error = &model.ExternalAPIAuthError{
			Status:     400,
			StatusText: "Username or password is wrong",
		}

		return response
	}

	//check agent setting if this ageny is enabled for external api
	if !agency.SettingsCheckExternalApi() {
		response.Error = &model.ExternalAPIAuthError{
			Status:     400,
			StatusText: "API access denied",
		}
		return response
	}

	t, err := auth.GenerateToken(user.UserName, authKey, user.Id)
	if err != nil {
		response.Error = &model.ExternalAPIAuthError{
			Status:     http.StatusExpectationFailed,
			StatusText: "Something is wrong",
		}
	}

	response.Token = t

	// agencySettings := m.AgencyRepository.GetSettings(user.AgencyId)

	// response.Timezone  =
	// bio := ""
	// enableInvite := false
	// logo := ""

	// if agencySettings != nil {
	// 	bio = agencySettings.Bio
	// 	enableInvite = agencySettings.EnableInvite

	// 	if agencySettings.AgencyLogo != nil {
	// 		logo = agencySettings.AgencyLogo.Url
	// 	}
	// }

	// // response.AuthAgency = &model.ExternalAPIAuthAgency{
	// // 	Id:                 agency.Id,
	// // 	Email:              agency.Email,
	// // 	Name:               agency.Name,
	// // 	Phone:              agency.Phone,
	// // 	Address:            "",
	// // 	Address1:           agency.Address1,
	// // 	Address2:           agency.Address2,
	// // 	AffiliateProfileId: agency.AffiliateProfileId,
	// // 	AgencySettings:     agency.AgencySettings,
	// // 	Bio:                bio,
	// // 	Country:            agency.Country,
	// // 	Postcode:           agency.PostCode,
	// // 	State:              agency.State,
	// // 	Suburb:             agency.Suburb,
	// // 	EnableInvite:       enableInvite,
	// // 	// InviteLink:         agency.AgencySettingsParams.Bio,
	// // 	Logo:      logo,
	// // 	ProfileId: agency.ProfileId,
	// // }

	// if agency.SettingsCheckMfa() {
	// 	m.MfaRepository.ClearMfa(user.Id)
	// }
	if response.Token != "" {
		response.Success = true
	}
	return response

}

func (m *ExternalAPIAction) PullBookingsIdsByCheckIn(request *model.BookingsSearch) *model.BookingIdsResponse {

	response := &model.BookingIdsResponse{}

	if !m.CheckPermission(m.Context.User.AgencyId, m.Context.User.Id, constants.ExternalApi_PullBookingIdsByCheckIn) {
		response.Success = false
		response.ErrorMessage = "Access Denied"
		return response
	}

	result := m.ExternalAPIRepository.PullBookingsIdsByCheckIn((*repository.SearchAPIBookingRequest)(request), m.Context.User.AgencyId, m.Context.User.Id)
	response.Success = true
	response.BookingIds = []int{}

	for _, item := range result {
		response.BookingIds = append(response.BookingIds, item.BookingId)
	}

	return response
}
func (m *ExternalAPIAction) PullBookingsIdsByModified(request *model.BookingsSearch) *model.BookingIdsResponse {

	response := &model.BookingIdsResponse{}

	if !m.CheckPermission(m.Context.User.AgencyId, m.Context.User.Id, constants.ExternalApi_PullBookingIdsByCheckIn) {
		response.Success = false
		response.ErrorMessage = "Access Denied"
		return response
	}

	result := m.ExternalAPIRepository.PullBookingsIdsByModified((*repository.SearchAPIBookingRequest)(request), m.Context.User.AgencyId, m.Context.User.Id)
	response.Success = true
	response.BookingIds = []int{}

	for _, item := range result {
		response.BookingIds = append(response.BookingIds, item.BookingId)
	}

	return response
}
func (m *ExternalAPIAction) CheckPermission(agencyId, userId, actionId int) bool {

	permissions := m.ExternalAPIRepository.ListPermissions(agencyId, userId, actionId)

	if len(permissions) > 0 {
		return true
	} else {
		return false
	}
}
func (m *ExternalAPIAction) PullBookingDetailsById(bookingId model.SearchBookingDetails) model.SearchBookingDetailsResponse {

	var response model.SearchBookingDetailsResponse
	if !m.CheckPermission(m.Context.User.AgencyId, m.Context.User.Id, constants.ExternalApi_PullBookingDetailsById) {
		response.Success = false
		response.ErrorMessage = "Access Denied"
		return response
	}
	searchResult := m.ExternalAPIRepository.PullBookingDetailsById((repository.SearchAPIBookingIdRequest)(bookingId))
	childrenAges := []int{}
	roomInfos := []*model.BookingRoom{}

	for _, searchItem := range searchResult.DetailInfo.Rooms {
		for _, guestItem := range searchItem.Guests {
			if guestItem.Type == "CH" {
				childrenAges = append(childrenAges, guestItem.Age)
			}
		}
		roomInfo := model.BookingRoom{
			Adults:       searchItem.Adults,
			Children:     searchItem.Children,
			ChildrenAges: childrenAges,
			BoardType:    searchItem.BoardType,
			Description:  searchResult.RoomType,
		}
		roomInfos = append(roomInfos, &roomInfo)
	}

	currency := utils.GetCurrencyFromProfile(searchResult.ProfileId)
	cancellationPoliciy := []model.ExternalApiCancellationPolicyItem{}
	cancellationPoliciy = append(cancellationPoliciy, model.ExternalApiCancellationPolicyItem{
		PenaltyValue:    0,
		PenaltyCurrency: currency,
		FromDate:        searchResult.CreatedAt.Format(utils.LayoutYYYYMMDD),
	})
	if searchResult.DetailInfo.CancellationDeadline != "" {
		cancellationPoliciy = append(cancellationPoliciy, model.ExternalApiCancellationPolicyItem{
			PenaltyValue:    searchResult.ProviderTotal,
			PenaltyCurrency: currency,
			FromDate:        searchResult.DetailInfo.CancellationDeadline,
		})
	}

	totalCost := model.TotalPrice{
		Currency:   currency,
		TotalPrice: searchResult.ProviderTotal,
	}

	hotel := m.HotelRepository.Get(searchResult.HotelId)

	result := &model.APIBookingResponse{
		Status:             "CNF",
		Nationality:        "EN",
		BookingId:          searchResult.BookingId,
		HotelId:            searchResult.HotelId,
		CheckIn:            searchResult.CheckIn.Format(utils.LayoutYYYYMMDD),
		CheckOut:           searchResult.CheckOut.Format(utils.LayoutYYYYMMDD),
		ProductType:        m.ExternalAPIRepository.GetProductType(searchResult.ProductTypeId),
		ProviderName:       searchResult.ProviderName,
		CancellationPolicy: cancellationPoliciy,
		CancellationText:   searchResult.DetailInfo.CancelPolicies,
		CreatedAt:          searchResult.CreatedAt.Format(utils.LayoutDDMMYYYY),
		Rooms:              roomInfos,
		TotalCost:          totalCost,
		HotelName:          searchResult.DetailInfo.HotelName,
		HotelAddress:       hotel.Address1,
		HotelLat:           hotel.Lat,
		HotelLng:           hotel.Lon,
		CountryName:        hotel.Country,
		CityName:           hotel.City,
	}

	if searchResult.CancelledDate.Format(utils.LayoutDDMMYYYY) != "01-01-0001" {
		result.CancelledDate = searchResult.CancelledDate.Format(utils.LayoutDDMMYYYY)
	}

	response.BookingDetail = result
	response.Success = true
	return response
}
