package action

import (
	"bufio"
	"database/sql"
	"encoding/csv"
	"fmt"
	"mime/multipart"
	"roomres/action"
	"roomres/action/email"
	"roomres/api/model"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"strings"
	"time"

	. "roomres/api/model"
	"roomres/api/repository"

	rr_repository "roomres/repository"

	//rrcontext "roomres/rrcontext"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
	"github.com/xuri/excelize/v2"
)

const (
	AgencySettingsFlagsEnableItineraryLogic              = 1 << iota
	AgencySettingsFlagsSendNotificationToGds             = 1 << iota
	AgencySettingsFlagsEnableItineraryExtraCodes         = 1 << iota
	AgencySettingsFlagsEnableVoucherAgentName            = 1 << iota
	AgencySettingsFlagsEnableVoucherNoNames              = 1 << iota
	AgencySettingsFlags5                                 = 1 << iota
	AgencySettingsFlags6                                 = 1 << iota
	AgencySettingsFlags7                                 = 1 << iota
	AgencySettingsFlags8                                 = 1 << iota
	AgencySettingsFlagsAllowDeferred                     = 1 << iota
	AgencySettingsFlags10                                = 1 << iota
	AgencySettingsFlags11                                = 1 << iota
	AgencySettingsFlagsVoucherUserAvatar                 = 1 << iota
	AgencySettingsFlagsVoucherUserAgencyLogoVsUserAvatar = 1 << iota
	AgencySettingsFlags14                                = 1 << iota
	AgencySettingsFlags15                                = 1 << iota
	AgencySettingsPaymentOnAccount                       = 1 << iota
)

type AgencyAction struct {
	Context                    echo.Context
	RRContext                  *rrcontext.Context
	AgencyRepository           *repository.AgencyRepository
	AgencyRoomresRepository    rr_repository.IAgencyRepository
	UserRoomresRepository      rr_repository.IUserRepository
	ProfileRepository          rr_repository.IProfileRepository
	AffiliateProfileRepository rr_repository.IAffiliateProfileRepository
	AgencyAction               *action.AgencyAction
	EmailAction                *email.EmailAction
}

func NewAgencyAction(context echo.Context, rrContext *rrcontext.Context) *AgencyAction {
	return &AgencyAction{
		Context:                    context,
		RRContext:                  rrContext,
		AgencyRepository:           repository.NewAgencyRepository(context.Get("db").(*gorm.DB)),
		ProfileRepository:          rrContext.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository: rrContext.RepositoryFactory.CreateAffiliateProfileRepository(),
		AgencyRoomresRepository:    rrContext.RepositoryFactory.CreateAgencyRepository(),
		UserRoomresRepository:      rrContext.RepositoryFactory.CreateUserRepository(),
		AgencyAction:               action.NewAgencyAction(rrContext),
		EmailAction:                email.NewEmailAction(rrContext),
	}
}

func (m *AgencyAction) GetAgencies(searchItem *AgencySearch) (agencies []*Agency, totalCount int, err error) {

	agencies, totalCount, err = m.AgencyRepository.FindAgencies(searchItem)
	return
}

func (m *AgencyAction) GetAllAgencies() (agencies []*AgencyShort, totalCount int, err error) {

	//agencies, totalCount, err = m.AgencyRepository.FindAllAgencies()
	agencies, totalCount, err = m.AgencyRepository.FindAllAgenciesShort()
	return
}

func (m *AgencyAction) GetAllAgencyType() (agencyTypes []*AgencyType, totalCount int, err error) {

	agencyTypes, totalCount, err = m.AgencyRepository.FindAllAgencyType()
	return
}

func (m *AgencyAction) GetAllAgencyBuyingGroup() (agencyBuyingGroups []*AgencyBuyingGroup, err error) {

	agencyBuyingGroups, err = m.AgencyRepository.FindAllAgencyBuyingGroups()
	return
}

func (m *AgencyAction) GetAllMarketingChannels() (marketingChannels []*MarketingChannel, err error) {

	marketingChannels, err = m.AgencyRepository.FindAllMarketingChannels()
	return
}

func (m *AgencyAction) GetAgency(id int) (*Agency, error) {
	agencyResult, err := m.AgencyRepository.Find(id)

	agencySettings := m.AgencyRoomresRepository.GetSettings(id)
	agencyResult.EnettECN = agencySettings.EnettEcn
	agencyResult.AgentsSeeAllBookings = agencySettings.AgentsSeeAllBookings
	agencyResult.NewCCAllAgents = agencySettings.NewCCAllAgents
	agencyResult.AgentAccessOwnCC = agencySettings.AgentAccessOwnCC
	agencyResult.EnableInvite = agencySettings.EnableInvite
	agencyResult.SaveCC = agencySettings.SaveCC
	agencyResult.AcquiringSource = agencySettings.Referral
	agencyResult.Notes = agencySettings.Notes

	companySettings := m.AgencyRoomresRepository.GetCompanySettings(id)

	if companySettings.Profile != nil {
		bank := &rr_repository.Bank{}
		w9 := &rr_repository.W9{}
		company := &rr_repository.Company{}
		profile := companySettings.Profile

		if profile.Bank != nil {
			bank = &rr_repository.Bank{
				Name:          profile.Bank.Name,
				State:         profile.Bank.State,
				Swift:         profile.Bank.Swift,
				Suburb:        profile.Bank.Suburb,
				Address:       profile.Bank.Address,
				Country:       profile.Bank.Country,
				Postcode:      profile.Bank.Postcode,
				AccountNo:     profile.Bank.AccountNo,
				PaymentMethod: profile.Bank.PaymentMethod,
			}
		} else {
			bank = nil
		}

		if profile.Company != nil {
			company = &rr_repository.Company{
				Name:                profile.Company.Name,
				Phone:               profile.Company.Phone,
				State:               profile.Company.State,
				Suburb:              profile.Company.Suburb,
				Address:             profile.Company.Address,
				Website:             profile.Company.Website,
				Postcode:            profile.Company.Postcode,
				IataCode:            profile.Company.IataCode,
				GroupName:           profile.Company.GroupName,
				AgencyTradeName:     profile.Company.AgencyTradeName,
				RegisteredCompanyNo: profile.Company.RegisteredCompanyNo,
			}
		} else {
			company = nil
		}

		if profile.W9 != nil {
			w9 = &rr_repository.W9{
				Ein:             profile.W9.Ein,
				Ssn:             profile.W9.Ssn,
				Name:            profile.W9.Name,
				State:           profile.W9.State,
				Suburb:          profile.W9.Suburb,
				Address:         profile.W9.Address,
				Country:         profile.W9.Country,
				Postcode:        profile.W9.Postcode,
				TaxClass:        profile.W9.TaxClass,
				TaxOther:        profile.W9.TaxOther,
				BusinessName:    profile.W9.BusinessName,
				TaxClassLlc:     profile.W9.TaxClassLlc,
				ExemptFatcaCode: profile.W9.ExemptFatcaCode,
				ExemptPayeeCode: profile.W9.ExemptPayeeCode,
			}
		} else {
			w9 = nil
		}

		agencyResult.Profile = &rr_repository.ProfileAgencyDetails{
			Bank:    bank,
			W9:      w9,
			Company: company,
		}
	}

	if (agencyResult.AgencySettings & AgencySettingsFlagsSendNotificationToGds) == AgencySettingsFlagsSendNotificationToGds {
		agencyResult.IsGdsIntegration = 1
	} else {
		agencyResult.IsGdsIntegration = 0
	}
	if (agencyResult.AgencySettings & AgencySettingsFlagsEnableItineraryExtraCodes) == AgencySettingsFlagsEnableItineraryExtraCodes {
		agencyResult.IsItineraryHotelCode = 1
	} else {
		agencyResult.IsItineraryHotelCode = 0
	}
	if (agencyResult.AgencySettings & AgencySettingsFlagsEnableVoucherAgentName) == AgencySettingsFlagsEnableVoucherAgentName {
		agencyResult.IsAgentNameOnVoucher = 1
	} else {
		agencyResult.IsAgentNameOnVoucher = 0
	}
	if (agencyResult.AgencySettings & AgencySettingsFlagsEnableVoucherNoNames) == AgencySettingsFlagsEnableVoucherNoNames {
		agencyResult.IsNoNamesOnVoucher = 1
	} else {
		agencyResult.IsNoNamesOnVoucher = 0
	}
	if (agencyResult.AgencySettings & AgencySettingsFlagsAllowDeferred) == AgencySettingsFlagsAllowDeferred {
		agencyResult.IsDeferredPayment = 1
	} else {
		agencyResult.IsDeferredPayment = 0
	}
	if (agencyResult.AgencySettings & AgencySettingsPaymentOnAccount) == AgencySettingsPaymentOnAccount {
		agencyResult.IsPoa = 1
	} else {
		agencyResult.IsPoa = 0
	}
	if (agencyResult.AgencySettings & AgencySettingsFlagsVoucherUserAvatar) == AgencySettingsFlagsVoucherUserAvatar {
		agencyResult.IsUseAvatarOnVoucher = 1
	} else {
		agencyResult.IsUseAvatarOnVoucher = 0
	}
	if (agencyResult.AgencySettings & AgencySettingsFlagsVoucherUserAgencyLogoVsUserAvatar) == AgencySettingsFlagsVoucherUserAgencyLogoVsUserAvatar {
		agencyResult.IsUseAgencyLogoOnVoucher = 1
	} else {
		agencyResult.IsUseAgencyLogoOnVoucher = 0
	}
	return agencyResult, err
}

func (m *AgencyAction) CreateAgency(agency *AgencyForWrite) error {
	return m.AgencyRepository.Create(agency)
}

func (m *AgencyAction) UpdateAgency(agency *Agency) (error, bool) {
	activated := false
	agencyOld, err := m.AgencyRepository.Find(agency.Id)
	if err != nil {
		return err, false
	}
	agencyForWrite := &AgencyForWrite{}
	agencyForWrite.Id = agency.Id
	agencyForWrite.Status = agency.Status

	profile := m.ProfileRepository.Get(agency.ProfileId, true)

	agencyForWrite.Country = profile.Name
	if agency.Status == 1 && agencyOld.Status == 0 {
		m.AgencyAction.SendProfileActivation(agency.Id)
		m.UserRoomresRepository.UpdateUserStatusByAgencyActivated(agency.Id, agency.ProfileId)
		activated = true
	}
	agencyForWrite.Name = agency.Name
	agencyForWrite.ProfileId = agency.ProfileId
	agencyForWrite.AffiliateProfileId = agency.AffiliateProfileId
	agencyForWrite.AgencyTypeId = agency.AgencyTypeId
	agencyForWrite.State = agency.State
	agencyForWrite.AgencySettings = agencyOld.AgencySettings
	agencyForWrite.EnettRefundOnly = agencyOld.EnettRefundOnly
	agencyForWrite.AllowUserPermissions = agencyOld.AllowUserPermissions
	agencyForWrite.AgencyBuyingGroupId = agency.AgencyBuyingGroupId
	agencyForWrite.MarketingChannelId = agency.MarketingChannelId

	agencySettings := m.AgencyRoomresRepository.GetSettings(agency.Id)
	agencySettings.Referral = agency.AcquiringSource
	m.AgencyRoomresRepository.SaveSettings(agencySettings)

	return m.AgencyRepository.Update(agencyForWrite), activated
}

func (m *AgencyAction) UpdateAgencyPayment(agency *Agency) (error, bool) {
	activated := false
	agencyOld, err := m.AgencyRepository.Find(agency.Id)
	if err != nil {
		return err, false
	}
	agencyForWrite := &AgencyForWrite{}
	agencyForWrite.Id = agencyOld.Id
	agencyForWrite.Status = agencyOld.Status
	agencyForWrite.Country = agencyOld.Country
	agencyForWrite.Name = agencyOld.Name
	agencyForWrite.ProfileId = agencyOld.ProfileId
	agencyForWrite.AffiliateProfileId = agencyOld.AffiliateProfileId
	agencyForWrite.AgencyTypeId = agencyOld.AgencyTypeId
	agencyForWrite.State = agencyOld.State
	agencyForWrite.AgencySettings = agencyOld.AgencySettings

	agencyForWrite.EnettRefundOnly = agency.EnettRefundOnly
	agencyForWrite.AllowUserPermissions = agency.AllowUserPermissions

	agencySettings := m.AgencyRoomresRepository.GetSettings(agency.Id)

	agencySettings.EnettEcn = agency.EnettECN
	agencySettings.SaveCC = agency.SaveCC
	agencySettings.NewCCAllAgents = agency.NewCCAllAgents
	agencySettings.AgentAccessOwnCC = agency.AgentAccessOwnCC

	m.AgencyRoomresRepository.SaveSettings(agencySettings)

	return m.AgencyRepository.Update(agencyForWrite), activated
}

func (m *AgencyAction) UpdateAgencyOperationSetting(operationSetting *AgencyOperationSetting) error {
	agency, err := m.AgencyRepository.Find(operationSetting.AgencyId)
	if err != nil {
		return err
	}
	agencyForWrite := &AgencyForWrite{}
	agencyForWrite.Id = operationSetting.AgencyId

	isGdsIntegrationBit := AgencySettingsFlagsSendNotificationToGds
	isItineraryHotelCodeBit := AgencySettingsFlagsEnableItineraryExtraCodes
	isAgentNameOnVoucherBit := AgencySettingsFlagsEnableVoucherAgentName
	isNoNamesOnVoucherBit := AgencySettingsFlagsEnableVoucherNoNames
	isDeferredPaymentBit := AgencySettingsFlagsAllowDeferred
	isUseAvatarOnVoucherBit := AgencySettingsFlagsVoucherUserAvatar
	isUseAgencyLogoOnVoucherBit := AgencySettingsFlagsVoucherUserAgencyLogoVsUserAvatar

	agency.AgencySettings &^= isGdsIntegrationBit
	agency.AgencySettings &^= isItineraryHotelCodeBit
	agency.AgencySettings &^= isAgentNameOnVoucherBit
	agency.AgencySettings &^= isNoNamesOnVoucherBit
	agency.AgencySettings &^= isDeferredPaymentBit
	agency.AgencySettings &^= isUseAvatarOnVoucherBit
	agency.AgencySettings &^= isUseAgencyLogoOnVoucherBit

	bit1 := operationSetting.IsGdsIntegration * isGdsIntegrationBit
	bit2 := operationSetting.IsItineraryHotelCode * isItineraryHotelCodeBit
	bit3 := operationSetting.IsAgentNameOnVoucher * isAgentNameOnVoucherBit
	bit4 := operationSetting.IsNoNamesOnVoucher * isNoNamesOnVoucherBit
	bit5 := operationSetting.IsDeferredPayment * isDeferredPaymentBit
	bit6 := operationSetting.IsUseAvatarOnVoucher * isUseAvatarOnVoucherBit
	bit7 := operationSetting.IsUseAgencyLogoOnVoucher * isUseAgencyLogoOnVoucherBit

	agencyForWrite.AgencySettings = agency.AgencySettings | (bit1 + bit2 + bit3 + bit4 + bit5 + bit6 + bit7)

	//fmt.Println("agencyForWrite.AgencySettings", agencyForWrite.AgencySettings)
	agencySettings := m.AgencyRoomresRepository.GetSettings(agency.Id)

	agencySettings.AgentsSeeAllBookings = operationSetting.AgentsSeeAllBookings
	agencySettings.EnableInvite = operationSetting.EnableInvite
	m.AgencyRoomresRepository.SaveSettings(agencySettings)

	return m.AgencyRepository.UpdateAgencyOperationSetting(agencyForWrite)
}

func (m *AgencyAction) UpdateAgencyNotes(agency *Agency) bool {
	activated := false
	agencyOld, err := m.AgencyRepository.Find(agency.Id)
	if err != nil {
		return false
	}
	agencyForWrite := &AgencyForWrite{}
	agencyForWrite.Id = agencyOld.Id

	agencySettings := m.AgencyRoomresRepository.GetSettings(agency.Id)

	agencySettings.Notes = agency.Notes
	activated = true
	m.AgencyRoomresRepository.SaveSettings(agencySettings)
	return activated
}

func (m *AgencyAction) DeleteAgency(id int) error {
	return m.AgencyRepository.Delete(id)
}

func (m *AgencyAction) RegisterForPaymentReset(request *model.AgencyPaymentResetRequest) *model.AgencyPaymentReset {

	agencyPaymentReset := m.AgencyRepository.RegisterForPaymentReset(request)

	return agencyPaymentReset
}

func (m *AgencyAction) EmailIsAvailable(request *model.EmailIsAvailableRequest) [][]string {

	agencyId := request.AgencyId
	emails := request.Emails
	response := m.AgencyRepository.EmailIsAvailable(agencyId, emails)

	return response
}

func (m *AgencyAction) DeactiveAvailableAgent(request *model.DeactiveAvailableAgentRequest) []*model.User {

	agencyId := request.AgencyId
	userIds := request.UserIds
	response := m.AgencyRepository.DeactiveAvailableAgent(agencyId, userIds)

	return response
}

func (m *AgencyAction) RegisterAgencies(request *model.AgenciesRegisterRequest) *AgenciesRegisterResponse {
	results := &AgenciesRegisterResponse{
		AgencyItems: []*AgencyRegisterItem{},
	}
	for _, agency := range request.Agencies {
		result := &AgencyRegisterItem{
			AgencyRecord:        agency.AgencyRecord,
			RootUser:            agency.RootUser,
			LogoUrl:             agency.LogoUrl,
			Registered:          false,
			ActivationEmailSent: false,
		}
		fmt.Printf("agency %s \n", agency.AgencyRecord.Email)

		repoAgency := m.AgencyRoomresRepository.Save(&rr_repository.Agency{
			Name:               agency.AgencyRecord.Name,
			Email:              agency.AgencyRecord.Email,
			Status:             rr_repository.AGENCY_STATUS_PENDING,
			Address1:           agency.AgencyRecord.Address1,
			Address2:           agency.AgencyRecord.Address2,
			AffiliateProfileId: agency.AgencyRecord.AffiliateProfileId,
			Country:            agency.AgencyRecord.Country,
			Phone:              agency.AgencyRecord.Phone,
			PostCode:           agency.AgencyRecord.PostCode,
			ProfileId:          agency.AgencyRecord.ProfileId,
			State:              agency.AgencyRecord.State,
			Suburb:             agency.AgencyRecord.Suburb,
			DeferDays:          4,
		})

		//update logo
		if agency.LogoUrl != "" {
			agencySettings := m.AgencyRoomresRepository.GetSettings(repoAgency.Id)

			agencySettings.AgencyLogo = &rr_repository.AgencyLogo{}

			agencySettings.AgencyLogo.Url = agency.LogoUrl

			agencySettings = m.AgencyRoomresRepository.UpdateSettings(agencySettings, agencySettings.AgencyLogo)

			m.AgencyRoomresRepository.UpdateAgencySettings(repoAgency.Id, agencySettings)
		}

		repoAgency.Status = rr_repository.AGENCY_STATUS_APPROVED

		m.AgencyRoomresRepository.UpdateAgencyStatus(repoAgency)

		//create lead agent
		agency.RootUser.AgencyId = repoAgency.Id
		//inviteToken, _ := utils.GenerateRandomString(32)
		inviteToken := m.UserRoomresRepository.GenerateInviteToken()

		newUser := &rr_repository.User{
			AgencyId:     agency.RootUser.AgencyId,
			Status:       rr_repository.USER_STATUS_INVITED,
			FirstName:    agency.RootUser.Firstname,
			LastName:     agency.RootUser.Lastname,
			Phone:        agency.AgencyRecord.Phone,
			Role:         rr_repository.ROLE_AGENT_ADMIN,
			Email:        agency.AgencyRecord.Email,
			UserName:     agency.AgencyRecord.Email,
			Password:     "$2y$10$rr.WIuvGjAKB9ZsjdzJBtuiK4tg2DrGWQhIbNhh6ugDLZBiibD9OO", //Test67543 //"$2y$10$4xwN3cYVutN36OlvDx4ssO2Uys3i9HIL0uwGgJ0.sJQ8Qk3RQX71." //TestTest
			UserSettings: &rr_repository.UserSettings{},
			UserDetails:  &rr_repository.UserDetails{},
			InviteToken:  inviteToken,
			InviteSource: sql.NullString{
				String: fmt.Sprintf("https://room-res.com/agent/invite/%s", inviteToken),
				Valid:  true,
			},
			PermissionObject:     &rr_repository.PermissionObject{Permissions: []int{}},
			CreatedAt:            time.Now().UTC(),
			UpdatedAt:            time.Now().UTC(),
			LoyaltyTierLevelId:   rr_repository.LoyaltyTierLevelEnumSilver,
			LoyaltyTierLevelDate: time.Now().UTC(),
		}
		m.UserRoomresRepository.Save(newUser)

		fmt.Println("newUser", newUser)
		result.Registered = true

		//send activation email
		m.EmailAction.SendGenericActivation(&utils.EmailAddress{Name: "Room-Res", Email: "support@room-res.com"}, repoAgency.Id, newUser.Id)
		result.ActivationEmailSent = true

		newUser.InviteSent = utils.NullTime{
			Time:  time.Now().UTC(),
			Valid: true,
		}

		m.UserRoomresRepository.UpdateInviteSentAt(newUser)

		results.AgencyItems = append(results.AgencyItems, result)
	}

	return results
}

func (m *AgencyAction) GetAgenciesFromCsv(file *multipart.FileHeader) (error, []*AgencyForFileImport) {

	agencies := []*AgencyForFileImport{}

	csvFile, err := file.Open()
	if err != nil {
		m.RRContext.Log.LogEvent(utils.EventTypeError, "GetAgenciesFromCsv -> excelize.OpenReader", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, agencies
	}
	defer csvFile.Close()

	reader := csv.NewReader(csvFile)
	reader.Comma = '\t'

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {

		if !tableReader.CheckCurrentRecord() {
			continue
		}

		agency := &AgencyForFileImport{AgencyRecord: &Agency{}, RootUser: &User{}}

		agency.AgencyRecord.Name = strings.TrimSpace(tableReader.GetValue("name"))

		agency.AgencyRecord.ProfileId, err = strconv.Atoi(tableReader.GetValue("profile_id"))
		if err != nil {
			return err, nil
		}

		agency.AgencyRecord.AffiliateProfileId, err = strconv.Atoi(tableReader.GetValue("affiliate_profile_id"))
		if err != nil {
			return err, nil
		}

		agency.AgencyRecord.Email = strings.ToLower(strings.TrimSpace(tableReader.GetValue("email")))
		agency.AgencyRecord.Phone = strings.TrimSpace(tableReader.GetValue("phone"))
		agency.AgencyRecord.Address1 = strings.TrimSpace(tableReader.GetValue("address1"))
		agency.AgencyRecord.Address2 = strings.TrimSpace(tableReader.GetValue("address2"))
		agency.AgencyRecord.State = strings.TrimSpace(tableReader.GetValue("state"))
		agency.AgencyRecord.Suburb = strings.TrimSpace(tableReader.GetValue("city"))
		agency.AgencyRecord.PostCode = strings.TrimSpace(tableReader.GetValue("zip"))
		agency.AgencyRecord.Country = strings.TrimSpace(tableReader.GetValue("country"))

		if value, ok := tableReader.CheckValue("first_name"); ok && value != "" {
			agency.RootUser.Firstname = strings.TrimSpace(tableReader.GetValue("first_name"))
			agency.RootUser.Lastname = strings.TrimSpace(tableReader.GetValue("last_name"))
		} else {
			agency.RootUser = nil
		}

		if len(m.UserRoomresRepository.ListByEmail(agency.AgencyRecord.Email)) > 0 ||
			len(m.UserRoomresRepository.ListByUserName(agency.AgencyRecord.Email)) > 0 {
			agency.RegisterationStatus = true
		} else {
			agency.RegisterationStatus = false
		}

		var profile *rr_repository.Profile
		var affiliateProfile *rr_repository.AffiliateProfile

		if profile = m.ProfileRepository.Get(agency.AgencyRecord.ProfileId, false); profile != nil {
			agency.AgencyRecord.ProfileName = profile.Name
		} else {
			agency.RegisterationStatus = true
		}

		if affiliateProfile = m.AffiliateProfileRepository.Get(agency.AgencyRecord.AffiliateProfileId); affiliateProfile != nil {
			agency.AgencyRecord.AffiliateProfileName = affiliateProfile.Name
		} else {
			agency.RegisterationStatus = true
		}

		if !agency.RegisterationStatus {

			agency.AgencyRecord.ActivationEmail = m.EmailAction.GenerateGenericActivationEmail(
				&rr_repository.Agency{
					Id:                 0,
					Name:               agency.AgencyRecord.Name,
					ProfileId:          agency.AgencyRecord.ProfileId,
					AffiliateProfileId: agency.AgencyRecord.AffiliateProfileId,
				},
				&rr_repository.User{
					FirstName: agency.RootUser.Firstname,
					AgencyId:  0,
				},
			)
		}

		agencies = append(agencies, agency)

		fmt.Printf("%v \n", agency)
	}
	return err, agencies
}

func (m *AgencyAction) GetAgenciesFromExcel(fileHeader *multipart.FileHeader) (error, []*AgencyForFileImport) {

	agencies := []*AgencyForFileImport{}

	file, err := fileHeader.Open()
	if err != nil {
		m.RRContext.Log.LogEvent(utils.EventTypeError, "GetAgenciesFromExcel -> fileHeader.Open", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, agencies
	}
	defer file.Close()

	excelFile, err := excelize.OpenReader(bufio.NewReader(file))

	if err != nil {
		m.RRContext.Log.LogEvent(utils.EventTypeError, "GetAgenciesFromExcel -> excelize.OpenReader", fmt.Sprintf("The file is not found || wrong root %s", err))
		return err, agencies
	}

	rows, err := excelFile.GetRows(excelFile.GetSheetName(0))
	for i, row := range rows {
		if i == 0 {
			continue
		}

		agency := &AgencyForFileImport{AgencyRecord: &Agency{}, RootUser: &User{}}
		agency.AgencyRecord.Name = row[getIndexByHeaderName("name", rows)]

		profileId_float, err := strconv.ParseFloat(row[getIndexByHeaderName("profile_id", rows)], 8)
		if err != nil {
			return err, nil
		}
		agency.AgencyRecord.ProfileId = int(profileId_float)

		affiliateProfileId_float, err := strconv.ParseFloat(row[getIndexByHeaderName("affiliate_profile_id", rows)], 8)
		if err != nil {
			return err, nil
		}
		agency.AgencyRecord.AffiliateProfileId = int(affiliateProfileId_float)

		agency.AgencyRecord.Email = strings.ToLower(row[getIndexByHeaderName("email", rows)])
		agency.AgencyRecord.Phone = strings.TrimSpace(row[getIndexByHeaderName("phone", rows)])
		agency.AgencyRecord.Address1 = strings.TrimSpace(row[getIndexByHeaderName("address1", rows)])
		agency.AgencyRecord.Address2 = strings.TrimSpace(row[getIndexByHeaderName("address2", rows)])
		agency.AgencyRecord.State = strings.TrimSpace(row[getIndexByHeaderName("state", rows)])
		agency.AgencyRecord.Suburb = strings.TrimSpace(row[getIndexByHeaderName("city", rows)])
		agency.AgencyRecord.PostCode = strings.TrimSpace(row[getIndexByHeaderName("zip", rows)])
		agency.AgencyRecord.Country = strings.TrimSpace(row[getIndexByHeaderName("country", rows)])

		if row[11] != "" {
			agency.RootUser.Firstname = strings.TrimSpace(row[getIndexByHeaderName("first_name", rows)])
			agency.RootUser.Lastname = strings.TrimSpace(row[getIndexByHeaderName("last_name", rows)])
		} else {
			agency.RootUser = nil
		}

		if len(m.UserRoomresRepository.ListByEmail(agency.AgencyRecord.Email)) > 0 ||
			len(m.UserRoomresRepository.ListByUserName(agency.AgencyRecord.Email)) > 0 {
			agency.RegisterationStatus = true
		} else {
			agency.RegisterationStatus = false
		}

		var profile *rr_repository.Profile
		var affiliateProfile *rr_repository.AffiliateProfile

		if profile = m.ProfileRepository.Get(agency.AgencyRecord.ProfileId, false); profile != nil {
			agency.AgencyRecord.ProfileName = profile.Name
		} else {
			agency.RegisterationStatus = true
		}

		if affiliateProfile = m.AffiliateProfileRepository.Get(agency.AgencyRecord.AffiliateProfileId); affiliateProfile != nil {
			agency.AgencyRecord.AffiliateProfileName = affiliateProfile.Name
		} else {
			agency.RegisterationStatus = true
		}

		if !agency.RegisterationStatus {

			agency.AgencyRecord.ActivationEmail = m.EmailAction.GenerateGenericActivationEmail(
				&rr_repository.Agency{
					Id:                 0,
					Name:               agency.AgencyRecord.Name,
					ProfileId:          agency.AgencyRecord.ProfileId,
					AffiliateProfileId: agency.AgencyRecord.AffiliateProfileId,
				},
				&rr_repository.User{
					FirstName: agency.RootUser.Firstname,
					AgencyId:  0,
				},
			)
		}

		agencies = append(agencies, agency)

		fmt.Printf("%v \n", agency)
	}
	return err, agencies
}

func getIndexByHeaderName(name string, rows [][]string) int {
	var index int
	for i, row := range rows {
		if i == 0 {
			for j, colCell := range row {
				if colCell == name {
					index = j
				}
			}
		} else {
			break
		}
	}
	return index
}
