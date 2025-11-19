package agencyprofile

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"
)

func (m *AgencyProfileAction) BasicData(request *agencyprofile.AgencyRegisterAURequest) *agencyprofile.RegisterDataResponse {

	rawCountryStates := m.CountryStateRepository.ListStates()
	rawUserRoles := m.UserRoleRepository.GetList()
	rawCountries := m.CountrySimpleRepository.List()
	rawMarketChannels := m.MarketChannelRepository.GetList()
	rawAgencyBuyingGroups := m.AgencyBuyingGroupRepository.GetList()
	rawAgencyTypes := m.AgencyTypeRepository.GetList()

	countryStates := []*agencyprofile.StateOption{}
	for _, rawCountryState := range rawCountryStates {
		countryState := &agencyprofile.StateOption{
			Id:          rawCountryState.Id,
			StateCode:   rawCountryState.StateCode,
			CountryCode: rawCountryState.CountryCode,
		}
		countryStates = append(countryStates, countryState)
	}

	userRoles := []*agencyprofile.RoleOption{}
	for _, rawUserRole := range rawUserRoles {
		userRole := &agencyprofile.RoleOption{
			Id:       rawUserRole.Id,
			RoleName: rawUserRole.RoleName,
		}
		userRoles = append(userRoles, userRole)
	}

	countries := []*agencyprofile.CountryOption{}
	for _, rawCountry := range rawCountries {
		country := &agencyprofile.CountryOption{
			Id:          rawCountry.Id,
			CountryCode: rawCountry.Code,
			CountryName: rawCountry.Name,
		}
		countries = append(countries, country)
	}

	marketChannelOptions := []*agencyprofile.MarketChannelOption{}
	for _, rawMarketChannel := range rawMarketChannels {
		marketChannelOption := &agencyprofile.MarketChannelOption{
			Id:          rawMarketChannel.Id,
			ChannelName: rawMarketChannel.ChannelName,
		}
		marketChannelOptions = append(marketChannelOptions, marketChannelOption)
	}

	agencyBuyingGroups := []*agencyprofile.AgencyBuyingOption{}

	for _, rawAgencyBuyingGroup := range rawAgencyBuyingGroups {
		agencyBuyingGroup := &agencyprofile.AgencyBuyingOption{
			Id:        rawAgencyBuyingGroup.Id,
			GroupName: rawAgencyBuyingGroup.BuyingGroupName,
		}
		agencyBuyingGroups = append(agencyBuyingGroups, agencyBuyingGroup)
	}

	agencyTypes := []*agencyprofile.AgencyTypeOption{}

	for _, rawAgencyType := range rawAgencyTypes {
		agencyType := &agencyprofile.AgencyTypeOption{
			Id:         rawAgencyType.Id,
			AgencyType: rawAgencyType.AgencyType,
		}
		agencyTypes = append(agencyTypes, agencyType)
	}

	basicDataResponse := &agencyprofile.RegisterDataResponse{
		Countries:      countries,
		States:         countryStates,
		UserRoles:      userRoles,
		MarketChannels: marketChannelOptions,
		BuyingGroups:   agencyBuyingGroups,
		AgencyTypes:    agencyTypes,
	}
	return basicDataResponse

}

// MARKET SPECIFIC LOGIC
func (m *AgencyProfileAction) AgencyRegisterAu(request *agencyprofile.AgencyRegisterAURequest) *agencyprofile.AgencyRegisterResponse {

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))

	if request.Accept != "1" {
		return agencyprofile.NewAgencyRegisterResponse(
			"Please accept Terms of Use.")
	}

	if agencies := m.AgencyRepository.ListByName(request.AgencyName); len(agencies) > 0 {
		return agencyprofile.NewAgencyRegisterResponse(
			"Your agency is already registered. Please contact your account manager to setup a new user account for you.")
	}

	if users := m.UserRepository.ListByUserName(request.Email); len(users) > 0 {
		return agencyprofile.NewAgencyRegisterResponse("The email address is already registered to an account.")
	}

	agency := &repository.Agency{}
	user := &repository.User{}
	agencyInviteCode := &repository.AgencyInviteCode{
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: utils.NullTime{},
	}

	agency.Country = request.CountryCode
	agency.State = request.State
	agency.ProfileId = repository.ProfileIdAuEnum
	agency.AffiliateProfileId = repository.AffiliateProfileIdRoomResEnum
	agency.DeferDays = deferred.DeferDays
	agency.Phone = request.Phone
	agency.Email = request.Email
	agency.Name = request.AgencyName
	agency.Status = repository.AGENCY_STATUS_PENDING
	agency.CreatedAt = time.Now()
	agency.UpdatedAt = time.Now()
	agency.MarketingChannelId = request.MarketingChannelId
	agency.AgencyBuyingGroupId = request.AgencyBuyingGroupId
	agency.AgencyTypeId = request.AgencyTypeId
	agency.UserRoleId = request.UserRoleId
	agency.Suburb = request.NearCity
	inviteToken := m.UserRepository.GenerateInviteToken()

	user.UserName = request.Email
	user.Email = request.Email
	user.FirstName = request.FirstName
	user.LastName = request.LastName
	user.Phone = request.Phone
	user.InviteToken = inviteToken
	user.Role = repository.ROLE_AGENT_ADMIN
	user.LoyaltyTierLevelId = repository.LoyaltyTierLevelEnumSilver
	user.LoyaltyTierLevelDate = time.Now().UTC()
	user.UserSettings = &repository.UserSettings{}
	user.UserDetails = &repository.UserDetails{}
	user.PermissionObject = &repository.PermissionObject{Permissions: []int{}}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	var err error
	user.Password, err = utils.BcryptPasswordHashDefault(request.Password)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Incorrect Password, please try a different password.")
	}

	user = m.UserRepository.Encode(user)

	err = m.AgencyRepository.CreateAgencyAndUser(agency, agencyInviteCode, user)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Registration Error,  please try again.")
	}

	fmt.Println("SendAgencyRegistration -- ", request)
	m.EmailAction.SendAgencyRegistration(user.Id)

	fmt.Println("SendAgencyRegistrationAdmin -- ", request)
	m.EmailAction.SendAgencyRegistrationAdmin(user.Id)

	return &agencyprofile.AgencyRegisterResponse{}
}

func (m *AgencyProfileAction) AgencyRegisterUs(request *agencyprofile.AgencyRegisterUSRequest) *agencyprofile.AgencyRegisterResponse {

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))

	/*
		if request.Accept != "1" {
			return agencyprofile.NewAgencyRegisterResponse(
				"Please accept Terms of Use.")
		}

	*/

	if agencies := m.AgencyRepository.ListByName(request.AgencyName); len(agencies) > 0 {
		return agencyprofile.NewAgencyRegisterResponse(
			"Your agency is already registered. Please contact your account manager to setup a new user account for you.")
	}

	if users := m.UserRepository.ListByUserName(request.Email); len(users) > 0 {
		return agencyprofile.NewAgencyRegisterResponse("The email address is already registered to an account.")
	}

	agency := &repository.Agency{}
	user := &repository.User{}
	agencyInviteCode := &repository.AgencyInviteCode{
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: utils.NullTime{},
	}

	agency.Country = "US"
	agency.ProfileId = repository.ProfileIdUsEnum
	agency.AffiliateProfileId = repository.AffiliateProfileIdRoomResEnum
	agency.DeferDays = deferred.DeferDays
	agency.Phone = request.Phone
	agency.Email = request.Email
	agency.Name = request.AgencyName
	agency.Status = repository.AGENCY_STATUS_PENDING
	agency.CreatedAt = time.Now()
	agency.UpdatedAt = time.Now()

	profileAgencyDetails := &repository.ProfileAgencyDetails{
		Company: &repository.Company{
			Name:                request.CompanyName,
			Phone:               request.Phone,
			State:               request.State,
			Suburb:              request.Suburb,
			Address:             request.Address1,
			Website:             request.Website,
			Postcode:            request.Phone,
			IataCode:            request.IataCode,
			GroupName:           request.GroupName,
			AgencyTradeName:     request.AgencyTradeName,
			RegisteredCompanyNo: request.RegisteredCompanyNo,
		},
	}

	companySettings := &repository.SettingCompany{
		Id:           0,
		SettingsJson: "{}",
		Profile:      profileAgencyDetails,
	}

	m.AgencyRepository.EncodeSettingCompany(companySettings)

	agency.AgencySettingsParams = &repository.AgencySettings{
		SettingsJson: companySettings.SettingsJson,
	}

	inviteToken := m.UserRepository.GenerateInviteToken()

	user.UserName = request.Email
	user.Email = request.Email
	user.FirstName = request.FirstName
	user.LastName = request.LastName
	user.Phone = request.Phone
	user.InviteToken = inviteToken
	user.Role = repository.ROLE_AGENT_ADMIN
	user.LoyaltyTierLevelId = repository.LoyaltyTierLevelEnumSilver
	user.LoyaltyTierLevelDate = time.Now().UTC()
	user.UserSettings = &repository.UserSettings{}
	user.UserDetails = &repository.UserDetails{}
	user.PermissionObject = &repository.PermissionObject{Permissions: []int{}}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	var err error
	user.Password, err = utils.BcryptPasswordHashDefault(request.Password)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Incorrect Password, please try a different password.")
	}

	user = m.UserRepository.Encode(user)

	err = m.AgencyRepository.CreateAgencyAndUser(agency, agencyInviteCode, user)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Registration Error,  please try again.")
	}

	fmt.Println("SendAgencyRegistration -- ", request)
	m.EmailAction.SendAgencyRegistration(user.Id)

	fmt.Println("SendAgencyRegistrationAdmin -- ", request)
	m.EmailAction.SendAgencyRegistrationAdmin(user.Id)

	return &agencyprofile.AgencyRegisterResponse{}
}

func (m *AgencyProfileAction) AgencyRegisterNz(request *agencyprofile.AgencyRegisterNZRequest) *agencyprofile.AgencyRegisterResponse {

	/*
		if request.Accept != "1" {
			return agencyprofile.NewAgencyRegisterResponse(
				"Please accept Terms of Use.")
		}

	*/

	if agencies := m.AgencyRepository.ListByName(request.AgencyName); len(agencies) > 0 {
		return agencyprofile.NewAgencyRegisterResponse(
			"Your agency is already registered. Please contact your account manager to setup a new user account for you.")
	}

	if users := m.UserRepository.ListByUserName(request.Email); len(users) > 0 {
		return agencyprofile.NewAgencyRegisterResponse("The email address is already registered to an account.")
	}

	agency := &repository.Agency{}
	user := &repository.User{}
	agencyInviteCode := &repository.AgencyInviteCode{
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: utils.NullTime{},
	}

	agency.Country = "NZ"
	agency.ProfileId = repository.ProfileIdNzEnum
	agency.AffiliateProfileId = repository.AffiliateProfileIdRoomResEnum
	agency.DeferDays = deferred.DeferDays
	agency.Phone = request.Phone
	agency.Email = request.Email
	agency.Name = request.AgencyName
	agency.Status = repository.AGENCY_STATUS_PENDING
	agency.CreatedAt = time.Now()
	agency.UpdatedAt = time.Now()

	profileAgencyDetails := &repository.ProfileAgencyDetails{
		Company: &repository.Company{
			Name:                request.CompanyName,
			Phone:               request.Phone,
			State:               request.State,
			Suburb:              request.Suburb,
			Address:             request.Address1,
			Website:             request.Website,
			Postcode:            request.Phone,
			IataCode:            request.IataCode,
			GroupName:           request.GroupName,
			AgencyTradeName:     request.AgencyTradeName,
			RegisteredCompanyNo: request.RegisteredCompanyNo,
		},
	}

	companySettings := &repository.SettingCompany{
		Id:           0,
		SettingsJson: "{}",
		Profile:      profileAgencyDetails,
	}

	m.AgencyRepository.EncodeSettingCompany(companySettings)

	agency.AgencySettingsParams = &repository.AgencySettings{
		SettingsJson: companySettings.SettingsJson,
	}

	inviteToken := m.UserRepository.GenerateInviteToken()

	user.UserName = request.Email
	user.Email = request.Email
	user.FirstName = request.FirstName
	user.LastName = request.LastName
	user.Phone = request.Phone
	user.InviteToken = inviteToken
	user.Role = repository.ROLE_AGENT_ADMIN
	user.LoyaltyTierLevelId = repository.LoyaltyTierLevelEnumSilver
	user.LoyaltyTierLevelDate = time.Now().UTC()
	user.UserSettings = &repository.UserSettings{}
	user.UserDetails = &repository.UserDetails{}
	user.PermissionObject = &repository.PermissionObject{Permissions: []int{}}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	var err error
	user.Password, err = utils.BcryptPasswordHashDefault(request.Password)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Incorrect Password, please try a different password.")
	}

	user = m.UserRepository.Encode(user)

	err = m.AgencyRepository.CreateAgencyAndUser(agency, agencyInviteCode, user)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Registration Error,  please try again.")
	}

	fmt.Println("SendAgencyRegistration -- ", request)
	m.EmailAction.SendAgencyRegistration(user.Id)

	fmt.Println("SendAgencyRegistrationAdmin -- ", request)
	m.EmailAction.SendAgencyRegistrationAdmin(user.Id)

	return &agencyprofile.AgencyRegisterResponse{}
}
func (m *AgencyProfileAction) AgencyRegisterIn(request *agencyprofile.AgencyRegisterINRequest) *agencyprofile.AgencyRegisterResponse {

	/*
		if request.Accept != "1" {
			return agencyprofile.NewAgencyRegisterResponse(
				"Please accept Terms of Use.")
		}

	*/

	if agencies := m.AgencyRepository.ListByName(request.AgencyName); len(agencies) > 0 {
		return agencyprofile.NewAgencyRegisterResponse(
			"Your agency is already registered. Please contact your account manager to setup a new user account for you.")
	}

	if users := m.UserRepository.ListByUserName(request.Email); len(users) > 0 {
		return agencyprofile.NewAgencyRegisterResponse("The email address is already registered to an account.")
	}

	agency := &repository.Agency{}
	user := &repository.User{}
	agencyInviteCode := &repository.AgencyInviteCode{
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: utils.NullTime{},
	}

	agency.Country = "IN"
	agency.ProfileId = repository.ProfileIdNzEnum
	agency.AffiliateProfileId = repository.AffiliateProfileIdRoomResEnum
	agency.DeferDays = deferred.DeferDays
	agency.Phone = request.Phone
	agency.Email = request.Email
	agency.Name = request.AgencyName
	agency.Status = repository.AGENCY_STATUS_PENDING
	agency.CreatedAt = time.Now()
	agency.UpdatedAt = time.Now()

	profileAgencyDetails := &repository.ProfileAgencyDetails{
		Company: &repository.Company{
			Name:                request.CompanyName,
			Phone:               request.Phone,
			State:               request.State,
			Suburb:              request.Suburb,
			Address:             request.Address1,
			Website:             request.Website,
			Postcode:            request.Phone,
			IataCode:            request.IataCode,
			GroupName:           request.GroupName,
			AgencyTradeName:     request.AgencyTradeName,
			RegisteredCompanyNo: request.RegisteredCompanyNo,
		},
	}

	companySettings := &repository.SettingCompany{
		Id:           0,
		SettingsJson: "{}",
		Profile:      profileAgencyDetails,
	}

	m.AgencyRepository.EncodeSettingCompany(companySettings)

	agency.AgencySettingsParams = &repository.AgencySettings{
		SettingsJson: companySettings.SettingsJson,
	}

	inviteToken := m.UserRepository.GenerateInviteToken()

	user.UserName = request.Email
	user.Email = request.Email
	user.FirstName = request.FirstName
	user.LastName = request.LastName
	user.Phone = request.Phone
	user.InviteToken = inviteToken
	user.Role = repository.ROLE_AGENT_ADMIN
	user.LoyaltyTierLevelId = repository.LoyaltyTierLevelEnumSilver
	user.LoyaltyTierLevelDate = time.Now().UTC()
	user.UserSettings = &repository.UserSettings{}
	user.UserDetails = &repository.UserDetails{}
	user.PermissionObject = &repository.PermissionObject{Permissions: []int{}}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	var err error
	user.Password, err = utils.BcryptPasswordHashDefault(request.Password)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Incorrect Password, please try a different password.")
	}

	user = m.UserRepository.Encode(user)

	err = m.AgencyRepository.CreateAgencyAndUser(agency, agencyInviteCode, user)

	if err != nil {
		return agencyprofile.NewAgencyRegisterResponse("Registration Error,  please try again.")
	}

	fmt.Println("SendAgencyRegistration -- ", request)
	m.EmailAction.SendAgencyRegistration(user.Id)

	fmt.Println("SendAgencyRegistrationAdmin -- ", request)
	m.EmailAction.SendAgencyRegistrationAdmin(user.Id)

	return &agencyprofile.AgencyRegisterResponse{}
}
