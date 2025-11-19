package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"roomres/constants"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	AGENCY_STATUS_PENDING     int = 0
	AGENCY_STATUS_APPROVED    int = 1
	AGENCY_STATUS_DEACTIVATED int = 10
)

type AgencyBasic struct {
	Id                 int `gorm:"primary_key;column:id"`
	Status             int `gorm:"column:status"`
	ProfileId          int `gorm:"column:profile_id"`
	AffiliateProfileId int `gorm:"column:affiliate_profile_id"`
	DeferDays          int `gorm:"column:defer_days"`
}

type NotBilledAmount struct {
	Id                int     `gorm:"column:id"`
	PoaNotBilledTotal float32 `gorm:"column:poa_not_billed_total"`
}

type UnpaidAmount struct {
	Id             int     `gorm:"column:id"`
	PoaUnpaidTotal float32 `gorm:"column:poa_unpaid_total"`
}

type DeferredTotal struct {
	Id            int     `gorm:"column:id"`
	DeferredTotal float32 `gorm:"column:deferred_total"`
}

func (m *AgencyBasic) TableName() string {
	return "agencies"
}

type AgencyShort struct {
	Id        int    `gorm:"primary_key;column:id"`
	Status    int    `gorm:"column:status"`
	ProfileId int    `gorm:"column:profile_id"`
	Name      string `gorm:"column:name"`
}

func (m *AgencyShort) TableName() string {
	return "agencies"
}

type Agency struct {
	Id       int    `gorm:"primary_key;column:id"`
	Status   int    `gorm:"column:status"`
	Name     string `gorm:"column:name"`
	Email    string `gorm:"column:email"`
	Address1 string `gorm:"column:address1"`
	Address2 string `gorm:"column:address2"`
	Suburb   string `gorm:"column:suburb"`
	State    string `gorm:"column:state"`
	PostCode string `gorm:"column:postcode"`
	Country  string `gorm:"column:country"`

	ItineraryCodePrefix string `gorm:"column:itinerary_code_prefix"`
	ItineraryCodeBody   string `gorm:"column:itinerary_code_body"`
	ProfileId           int    `gorm:"column:profile_id"`
	AffiliateProfileId  int    `gorm:"column:affiliate_profile_id"`
	AgencySettings      int    `gorm:"column:agency_settings"`
	Phone               string `gorm:"column:phone"`

	FinanceContact sql.NullString `gorm:"column:finance_contact"`
	FinanceEmail   sql.NullString `gorm:"column:finance_email"`

	EnettRefundOnly      bool `gorm:"column:enett_refund_only"`
	AllowUserPermissions bool `gorm:"column:allow_user_permissions"`

	DeferDays int `gorm:"column:defer_days"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`

	LoyaltyActivatedAt utils.NullTime `gorm:"column:loyalty_activated_at"`

	AgencySettingsParams *AgencySettings `gorm:"-" json:"-"`

	BookTreshhold sql.NullInt64 `gorm:"column:book_treshold"`

	AgencyDetails sql.NullString `gorm:"column:agency_details"`

	InternalCode sql.NullString `gorm:"column:internal_code"`

	ExcludedProviders   string `gorm:"excluded_providers"`
	IncludedProviders   string `gorm:"included_providers"`
	CreditLimit         int    `gorm:"credit_limit"`
	CreditDeferLimit    int    `gorm:"credit_defer_limit"`
	UserRoleId          int    `gorm:"user_role_id"`
	MarketingChannelId  int    `gorm:"marketing_channel_id"`
	AgencyBuyingGroupId int    `gorm:"agency_buying_group_id"`
	AgencyTypeId        int    `gorm:"agency_type_id"`
}

func (m *Agency) TableName() string {
	return "agencies"
}

func (m *Agency) GetExcludedProviders() []int {

	return utils.SplitIntoInts(m.ExcludedProviders, "|")
}

func (m *Agency) GetIncludedProviders() []int {

	return utils.SplitIntoInts(m.IncludedProviders, "|")
}

func (m *Agency) IsLoyaltyActive() bool {
	return m.LoyaltyActivatedAt.Valid
}

func (m *Agency) IsActive() bool {
	return m.Status == AGENCY_STATUS_APPROVED
}

func (m *Agency) CheckSupplierExclusion(supplierId int, providersExcludedByDefault string) bool {

	if supplierId == HotelCollectProviderId && !m.SettingsHotelCollect3Rates() {
		return true
	}

	for _, providerId := range m.GetExcludedProviders() {

		if providerId == supplierId {
			return true
		}
	}

	for _, providerId := range utils.SplitIntoInts(providersExcludedByDefault, "|") {

		if providerId == supplierId {

			for _, includedProviderId := range m.GetIncludedProviders() {

				if supplierId == includedProviderId {

					return false
				}
			}

			return true
		}
	}

	return false
}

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
	AgencySettingsCustomizedQuotes                       = 1 << iota
	AgencySettingsCustomizedQuotesHoldingLogic           = 1 << iota
	AgencySettingsPaymentOnAccount                       = 1 << iota
	AgencySettingsGuestSellPrice                         = 1 << iota
	AgencySettingsGuestPOAGSTon                          = 1 << iota
	AgencySettingsHotelCollect3Rates                     = 1 << iota
	AgencySettingsDSNOPayment                            = 1 << iota
	AgencySettingsUpsellAttractions                      = 1 << iota
	AgencySettingsMFA                                    = 1 << iota
	AgencySettingsCreditLimit                            = 1 << iota
	AgencySettingsBnplPOAConfirmationInvoice             = 1 << iota
	AgencyAllowBookingFee                                = 1 << iota
	AgencyAllowExternalApi                               = 1 << iota
	AgencyAllowFavouriteHotelAgency                      = 1 << iota
	AgencyAllowFavouriteHotelAgent                       = 1 << iota
)

func (m *Agency) SettingsCheckFavouriteHotel() bool {
	return m.SettingsCheckFavouriteHotelAgency() || m.SettingsCheckFavouriteHotelAgent()
}

func (m *Agency) SettingsCheckFavouriteHotelAgency() bool {
	return utils.CheckFlag(m.AgencySettings, AgencyAllowFavouriteHotelAgency)
}

func (m *Agency) SettingsCheckFavouriteHotelAgent() bool {
	return utils.CheckFlag(m.AgencySettings, AgencyAllowFavouriteHotelAgent)
}

func (m *Agency) SettingsCheckExternalApi() bool {
	return utils.CheckFlag(m.AgencySettings, AgencyAllowExternalApi)
}

func (m *Agency) SettingsCheckVoucherNoNames() bool {
	return (m.AgencySettings & AgencySettingsFlagsEnableVoucherNoNames) == AgencySettingsFlagsEnableVoucherNoNames
}
func (m *Agency) SettingsAutoBNPLPOAConfirmationInvoice() bool {
	return (m.AgencySettings & AgencySettingsBnplPOAConfirmationInvoice) == AgencySettingsBnplPOAConfirmationInvoice
}
func (m *Agency) SettingsCheckMfa() bool {
	return (m.AgencySettings & AgencySettingsMFA) == AgencySettingsMFA
}
func (m *Agency) SettingsCheckVoucherAgentName() bool {
	return (m.AgencySettings & AgencySettingsFlagsEnableVoucherAgentName) == AgencySettingsFlagsEnableVoucherAgentName
}

func (m *Agency) SettingsCheckGdsIntegration() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsFlagsSendNotificationToGds)
}
func (m *Agency) SettingsAllowBookingFee() bool {
	return utils.CheckFlag(m.AgencySettings, AgencyAllowBookingFee)
}

func (m *Agency) SettingsCheckDeferred() bool {

	if m.ProfileId == ProfileIdAU {
		return true
	}

	if m.ProfileId == ProfileIdUS {
		return true
	}

	if m.ProfileId == ProfileIdNZ {
		return true
	}

	if m.ProfileId == ProfileIdIN {
		return true
	}

	return utils.CheckFlag(m.AgencySettings, AgencySettingsFlagsAllowDeferred)
}

func (m *Agency) SettingsCheckGenericBrand() bool {
	if m.Id == 5725 {
		return true
	}
	return false
}

func (m *Agency) SettingsCheckCreditLimit() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsCreditLimit)
}

func (m *Agency) SettingsCheckVoucherUserAvatar() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsFlagsVoucherUserAvatar)
}

func (m *Agency) SettingsCheckVoucherUserAgencyLogoVsUserAvatar() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsFlagsVoucherUserAgencyLogoVsUserAvatar)
}

func (m *Agency) SettingsCheckCustomizedQuotes() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsCustomizedQuotes)
}

func (m *Agency) SettingsCheckPaymentOnAccount() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsPaymentOnAccount)
}

func (m *Agency) SettingsGuestSellPrice() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsGuestSellPrice)
}

func (m *Agency) SettingsGuestPOAGSTon() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsGuestPOAGSTon)
}

func (m *Agency) SettingsHotelCollect3Rates() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsHotelCollect3Rates)
}

func (m *Agency) SettingsDSNOPayment() bool {
	return utils.CheckFlag(m.AgencySettings, AgencySettingsDSNOPayment)
}

func (m *Agency) SettingsUpsellAttractions() bool {

	return m.ProfileId == ProfileIdAU

	//return utils.CheckFlag(m.AgencySettings, AgencySettingsUpsellAttractions)
}

func (m *Agency) SettingsEarningInsteadOfCommission(providerId int) bool {

	// m.ProfileId == ProfileIdAU &&    to be a profile for India

	return providerId == constants.RapidOta && (m.Id == 4296 || m.Id == 8863 || m.ProfileId == ProfileIdIN)
}

func IsSecondPoaBnplLogic(profileId int) bool {
	if profileId == ProfileIdIN {
		return true
	}
	return false
}

type AgencySettings struct {
	Id           int    `gorm:"primary_key;column:id"`
	SettingsJson string `gorm:"column:settings"`

	AgencyStripe         *AgencyStripe `gorm:"-"`
	EnettEcn             string        `gorm:"-"`
	AgencyLogo           *AgencyLogo   `gorm:"-"`
	Bio                  string        `gorm:"-"`
	AgentsSeeAllBookings bool          `gorm:"-"`
	NewCCAllAgents       bool          `gorm:"-"`
	AgentAccessOwnCC     bool          `gorm:"-"`
	EnableInvite         bool          `gorm:"-"`
	SaveCC               bool          `gorm:"-"`
	Referral             string        `gorm:"-"`
	Notes                string        `gorm:"-"`

	//AgencySettingsParams *AgencySettingsParams `gorm:"-"`
}

/*
type AgencySettingsParams struct {
	AgencyStripe         *AgencyStripe
	EnettEcn             string
	AgencyLogo           *AgencyLogo
	Bio                  string
	AgentsSeeAllBookings bool
}*/

func (m *AgencySettings) TableName() string {
	return "agencies"
}

type SettingCompany struct {
	Id           int    `gorm:"primary_key;column:id"`
	SettingsJson string `gorm:"column:settings"`

	Profile *ProfileAgencyDetails `json:"profile"`
}

type ProfileAgencyDetails struct {
	Bank    *Bank    `json:"bank,omitempty" gorm:"-"`
	W9      *W9      `json:"w9,omitempty" gorm:"-"`
	Company *Company `json:"company,omitempty" gorm:"-"`
}

type W9 struct {
	Ein             string `json:"ein,omitempty" gorm:"-"`
	Ssn             string `json:"ssn,omitempty" gorm:"-"`
	Name            string `json:"name,omitempty" gorm:"-"`
	State           string `json:"state,omitempty" gorm:"-"`
	Suburb          string `json:"suburb,omitempty" gorm:"-"`
	Address         string `json:"address,omitempty" gorm:"-"`
	Country         string `json:"country,omitempty" gorm:"-"`
	Postcode        string `json:"postcode,omitempty" gorm:"-"`
	TaxClass        string `json:"tax_class,omitempty" gorm:"-"`
	TaxOther        string `json:"tax_other,omitempty" gorm:"-"`
	BusinessName    string `json:"business_name,omitempty" gorm:"-"`
	TaxClassLlc     string `json:"tax_class_llc,omitempty" gorm:"-"`
	ExemptFatcaCode string `json:"exempt_fatca_code,omitempty" gorm:"-"`
	ExemptPayeeCode string `json:"exempt_payee_code,omitempty" gorm:"-"`
	RequiredTxt     string `json:"required_txt,omitempty" gorm:"-"`
}

type Company struct {
	Name                string `json:"name" gorm:"-"`
	Phone               string `json:"phone" gorm:"-"`
	State               string `json:"state" gorm:"-"`
	Suburb              string `json:"suburb" gorm:"-"`
	Address             string `json:"address" gorm:"-"`
	Website             string `json:"website" gorm:"-"`
	Postcode            string `json:"postcode" gorm:"-"`
	IataCode            string `json:"iata_code" gorm:"-"`
	GroupName           string `json:"group_name" gorm:"-"`
	AgencyTradeName     string `json:"agency_trade_name" gorm:"-"`
	RegisteredCompanyNo string `json:"registered_company_no" gorm:"-"`
}

type Bank struct {
	Name          string `json:"name,omitempty" gorm:"-"`
	State         string `json:"state,omitempty" gorm:"-"`
	Swift         string `json:"swift,omitempty" gorm:"-"`
	Suburb        string `json:"suburb,omitempty" gorm:"-"`
	Address       string `json:"address,omitempty" gorm:"-"`
	Country       string `json:"country,omitempty" gorm:"-"`
	Postcode      string `json:"postcode,omitempty" gorm:"-"`
	AccountNo     string `json:"account_no,omitempty" gorm:"-"`
	PaymentMethod string `json:"payment_method,omitempty" gorm:"-"`
}

func (m *SettingCompany) TableName() string {
	return "agencies"
}

type AgencyLogo struct {
	FilePath     string `json:"filepath"`
	LastModified int64  `json:"lastModified"`
	Url          string `json:"url"`
}

type AgencyStripe struct {
	Id string `json:"id"`
}

type IAgencyRepository interface {
	List() []*Agency
	ListShort() []*AgencyShort
	ListByName(agencyName string) []*Agency
	ListByProfileId(profileId int) []*Agency
	ListByProfileAndStatus(profileId []int, statuses []int) []*Agency
	ListByAgencySettingMask(mask int) []*Agency
	Get(id int) *Agency
	GetNotBilledAmount(id int) float32
	GetUnpaidAmount(id int) float32
	GetDeferrdTotal(id int) float32
	GetBasic(id int) *AgencyBasic
	Save(agency *Agency) *Agency
	GetSettings(id int) *AgencySettings
	GetCompanySettings(id int) *SettingCompany
	SaveSettings(agencySettings *AgencySettings)
	UpdateAgencyStatus(agency *Agency) error
	UpdateAgencyDetail(agency *Agency) error
	UpdateAgencySettings(agencyId int, settings *AgencySettings) error
	UpdateAgencySettingsJson(agencyId int, settingsJson string) error
	UpdateAgencyBookings3MonthsCounters()

	UpdateSettings(settings *AgencySettings, agencyLogo *AgencyLogo) *AgencySettings

	EncodeSettingCompany(settings *SettingCompany)
	CreateAgencyAndUser(agency *Agency, agencyInviteCode *AgencyInviteCode, user *User) error
}

type AgencyRepository struct {
	BaseRepository
}

func NewAgencyRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AgencyRepository {

	rep := &AgencyRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AgencyRepository) GetUnpaidAmount(id int) float32 {
	ormDb := m.GetConnection()
	var unpaidAmounts []*UnpaidAmount
	ormDb.Raw(`
		select a.id,
			sum(coalesce(pig.total_amount,0.0)) as poa_unpaid_total
		from agencies a
			left outer join payable_invoice_group pig on pig.agency_id = a.id and pig.paid_at is null
		where a.id = ?
		group by a.id
	`, id).Find(&unpaidAmounts)

	if len(unpaidAmounts) > 0 {
		return unpaidAmounts[0].PoaUnpaidTotal
	} else {
		return 0
	}

	return 11
}

func (m *AgencyRepository) GetDeferrdTotal(id int) float32 {
	ormDb := m.GetConnection()
	var deferredTotals []*DeferredTotal
	ormDb.Raw(`
			select
			a.id,
			coalesce(b.deferred_total, 0.0) as deferred_total
			from agencies a
				left outer join
				(
					select b.agency_id,
							sum(b.total) as deferred_total
					from bookings b
					where b.status = 109 and b.agency_id = ?
					group by b.agency_id
				) as b on a.id = b.agency_id
			where a.id = ?
	`, id, id).Find(&deferredTotals)

	if len(deferredTotals) > 0 {
		return deferredTotals[0].DeferredTotal
	} else {
		return 0
	}

	return 11
}

func (m *AgencyRepository) GetNotBilledAmount(id int) float32 {
	ormDb := m.GetConnection()
	var notBilledAmounts []*NotBilledAmount
	ormDb.Raw(`
		select
			a.id,
			coalesce(b.poa_not_billed_total, 0.0) as poa_not_billed_total
		from agencies a
			left outer join
			(
				select b.agency_id,
						sum(b.total) as poa_not_billed_total
				from bookings b
						left outer join payable_invoice pi on b.id = pi.booking_id
				where b.status = 5
					and b.payment_type = 'poa'
					and pi.id is null
					and b.agency_id = ?
				group by b.agency_id
			) as b on a.id = b.agency_id
		where a.id = ?
	`, id, id).Find(&notBilledAmounts)

	if len(notBilledAmounts) > 0 {
		return notBilledAmounts[0].PoaNotBilledTotal
	} else {
		return 0
	}
}

func (m *AgencyRepository) Get(id int) *Agency {

	ormDb := m.GetConnection()

	var agency Agency

	if ormDb.First(&agency, id).RecordNotFound() {
		return nil
	} else {

		//a, _ := json.Marshal(agency)
		//fmt.Printf("%s \n", string(a))

		return &agency
	}
}

func (m *AgencyRepository) GetBasic(id int) *AgencyBasic {

	ormDb := m.GetConnection()

	var agency AgencyBasic

	if ormDb.First(&agency, id).RecordNotFound() {
		return nil
	} else {

		//a, _ := json.Marshal(agency)
		//fmt.Printf("%s \n", string(a))

		return &agency
	}
}

func (m *AgencyRepository) ListByProfileId(profileId int) []*Agency {

	ormDb := m.GetConnection()

	var agencies []*Agency

	ormDb.Where("profile_id=?", profileId).Find(&agencies)

	return agencies
}

func (m *AgencyRepository) ListByProfileAndStatus(profileId []int, statuses []int) []*Agency {

	ormDb := m.GetConnection()

	var agencies []*Agency

	ormDb.Where("profile_id in (?) and status in (?)", profileId, statuses).Find(&agencies)

	return agencies
}

func (m *AgencyRepository) ListByName(agencyName string) []*Agency {
	ormDb := m.GetConnection()

	var agencies []*Agency

	ormDb.Where("name = ?", agencyName).Find(&agencies)

	return agencies
}

func (m *AgencyRepository) ListByAgencySettingMask(settingsMask int) []*Agency {
	ormDb := m.GetConnection()

	var agencies []*Agency

	ormDb.Where("status & ? = ?", settingsMask, settingsMask).Find(&agencies)

	return agencies
}

func (m *AgencyRepository) List() []*Agency {

	ormDb := m.GetConnection()

	var agencies []*Agency

	ormDb.Find(&agencies)

	return agencies
}

func (m *AgencyRepository) ListShort() []*AgencyShort {

	ormDb := m.GetConnection()

	var agencies []*AgencyShort

	ormDb.Raw(`
		select id, status, profile_id, name from agencies
	`).Find(&agencies)

	return agencies
}

func (m *AgencyRepository) Save(agency *Agency) *Agency {

	ormDb := m.GetConnection()

	if agency.Id == 0 {

		ormDb.Create(agency)
	} else {

		ormDb.Save(agency)
	}

	return agency
}

func (m *AgencyRepository) GetSettings(id int) *AgencySettings {

	ormDb := m.GetConnection()

	var agencySettings AgencySettings

	if ormDb.First(&agencySettings, id).RecordNotFound() {
		return nil
	} else {

		//fmt.Printf("qqqq agencysettings : %v \n", agencySettings.SettingsJson)

		m.DecodeSettings(&agencySettings)
		return &agencySettings
	}
}

func (m *AgencyRepository) GetCompanySettings(id int) *SettingCompany {

	ormDb := m.GetConnection()

	var setting SettingCompany

	if ormDb.First(&setting, id).RecordNotFound() {
		return nil
	} else {

		m.DecodeSettingCompany(&setting)
		return &setting
	}
}

func (m *AgencyRepository) SaveSettings(agencySettings *AgencySettings) {

	ormDb := m.GetConnection()

	m.EncodeSettings(agencySettings)

	ormDb.Save(agencySettings)
}

func (m *AgencyRepository) UnmarshalSettings(settings *AgencySettings) map[string]*json.RawMessage {
	var s map[string]*json.RawMessage

	err := json.Unmarshal([]byte(settings.SettingsJson), &s)

	if err != nil {
		panic(err)
	}

	return s
}

func (m *AgencyRepository) UnmarshalCompanySettings(settings *SettingCompany) map[string]*json.RawMessage {
	var s map[string]*json.RawMessage

	err := json.Unmarshal([]byte(settings.SettingsJson), &s)

	if err != nil {
		panic(err)
	}

	return s
}

func (m *AgencyRepository) EncodeSettings(settings *AgencySettings) {

	s := m.UnmarshalSettings(settings)

	if settings.AgencyStripe == nil {

		delete(s, "stripe")
	} else {

		a, _ := json.Marshal(settings.AgencyStripe)
		b := json.RawMessage(a)

		s["stripe"] = &b
	}

	s["agents_see_all_bookings"] = utils.GenerateRawMessageBool(settings.AgentsSeeAllBookings)
	s["save_cc"] = utils.GenerateRawMessageBool(settings.SaveCC)
	s["agent_access_own_cc"] = utils.GenerateRawMessageBool(settings.AgentAccessOwnCC)
	s["new_cc_all_agents"] = utils.GenerateRawMessageBool(settings.NewCCAllAgents)
	s["enable_invite"] = utils.GenerateRawMessageBool(settings.EnableInvite)

	if settings.EnettEcn == "" {
		delete(s, "enett_ecn")
	} else {
		s["enett_ecn"] = utils.GenerateRawMessageString(settings.EnettEcn)
	}

	s["referral"] = utils.GenerateRawMessageString(settings.Referral)

	s["bio"] = utils.GenerateRawMessageString(settings.Bio)

	s["notes"] = utils.GenerateRawMessageString(settings.Notes)

	data, _ := json.Marshal(s)

	settings.SettingsJson = string(data)
}

func (m *AgencyRepository) UpdateSettings(settings *AgencySettings, agencyLogo *AgencyLogo) *AgencySettings {

	rawSettings := m.UnmarshalSettings(settings)

	rawSettings = m.UpdateLogoSettings(rawSettings, agencyLogo)
	settings.AgencyLogo = agencyLogo

	data, _ := json.Marshal(rawSettings)
	settings.SettingsJson = string(data)

	return settings
}

func (m *AgencyRepository) UpdateLogoSettings(rawSettings map[string]*json.RawMessage, agencyLogo *AgencyLogo) map[string]*json.RawMessage {

	agencyLogoJson, err := json.Marshal(agencyLogo)

	if err != nil {
		fmt.Println("UpdateLogoSettings", err)

		return rawSettings
	}

	//var b bytes.Buffer

	//json.HTMLEscape(&b, agencyLogoJson)

	q, err := json.Marshal(string(agencyLogoJson))

	if err != nil {
		fmt.Println("UpdateLogoSettings", err)

		return rawSettings
	}

	//fmt.Println("original", agencyLogo)

	//fmt.Println("test escape:", string(b.Bytes()), string(agencyLogoJson), string(q), err)

	agencyLogoJsonRaw := json.RawMessage(q)

	rawSettings["logo"] = &agencyLogoJsonRaw

	return rawSettings
}

func (m *AgencyRepository) DecodeSettings(settings *AgencySettings) {

	s := m.UnmarshalSettings(settings)

	if _, ok := s["stripe"]; ok {
		var agencyStripe AgencyStripe
		err := json.Unmarshal(*s["stripe"], &agencyStripe)
		if err != nil {
			panic(err)
		}

		settings.AgencyStripe = &agencyStripe
	} else {
		settings.AgencyStripe = nil
	}

	if enettEcn, ok := s["enett_ecn"]; ok {
		settings.EnettEcn = strings.Trim(string(*enettEcn), "\"")
	}

	if referral, ok := s["referral"]; ok {
		settings.Referral = strings.Trim(string(*referral), "\"")
	}

	if _, ok := s["logo"]; ok {

		logoJson := string(*s["logo"])

		if len(logoJson) > 2 {
			logoJson = strings.Replace(logoJson[1:len(logoJson)-1], `\"`, `"`, -1)
			logoJson = strings.Replace(logoJson, `\\`, ``, -1)
		}

		fmt.Println(">>>", logoJson, "<<<")

		var agencyLogo AgencyLogo
		err := json.Unmarshal([]byte(logoJson), &agencyLogo)
		if err != nil {
			fmt.Println("agency repository DecodeSettings", err)
			//panic(err)
		}

		settings.AgencyLogo = &agencyLogo
	}

	if bio, ok := s["bio"]; ok {
		settings.Bio = strings.Trim(string(*bio), "\"")
	}

	if bio, ok := s["notes"]; ok {
		settings.Notes = strings.Trim(string(*bio), "\"")
	}

	if agentsSeeAllBookings, ok := s["agents_see_all_bookings"]; ok {
		var err error
		settings.AgentsSeeAllBookings, err = strconv.ParseBool(string(*agentsSeeAllBookings))
		if err != nil {
			settings.AgentsSeeAllBookings = false
		}
	} else {
		settings.AgentsSeeAllBookings = false
	}

	if saveCC, ok := s["save_cc"]; ok {
		var err error
		settings.SaveCC, err = strconv.ParseBool(string(*saveCC))
		if err != nil {
			settings.SaveCC = false
		}
	} else {
		settings.SaveCC = false
	}

	if agentAccessOwnCC, ok := s["agent_access_own_cc"]; ok {
		var err error
		settings.AgentAccessOwnCC, err = strconv.ParseBool(string(*agentAccessOwnCC))
		if err != nil {
			settings.AgentAccessOwnCC = false
		}
	} else {
		settings.AgentAccessOwnCC = false
	}

	if newCCAllAgents, ok := s["new_cc_all_agents"]; ok {
		var err error
		settings.NewCCAllAgents, err = strconv.ParseBool(string(*newCCAllAgents))
		if err != nil {
			settings.NewCCAllAgents = false
		}
	} else {
		settings.NewCCAllAgents = false
	}

	if enableInvite, ok := s["enable_invite"]; ok {
		var err error
		settings.EnableInvite, err = strconv.ParseBool(string(*enableInvite))
		if err != nil {
			settings.EnableInvite = false
		}
	} else {
		settings.EnableInvite = false
	}

	/*
		agencySettingsParams := &AgencySettingsParams{}
		copier.Copy(agencySettingsParams, settings)

		settings.AgencySettingsParams = agencySettingsParams
	*/
	/*
		a111, _ := json.Marshal(settings)
		fmt.Printf("aaa %s \n", string(a111))
		b111, _ := json.Marshal(settings.AgencySettingsParams)
		fmt.Printf("bbb %s \n", string(b111))
	*/

	//fmt.Printf("qqqq1 agencysettings : %v \n", settings)
}

func (m *AgencyRepository) EncodeSettingCompany(settings *SettingCompany) {

	s := m.UnmarshalCompanySettings(settings)

	if settings.Profile == nil {
		delete(s, "profile")
	} else {
		a, _ := json.Marshal(settings.Profile)
		b := json.RawMessage(a)

		s["profile"] = &b
	}

	data, _ := json.Marshal(s)

	settings.SettingsJson = string(data)
}

func (m *AgencyRepository) DecodeSettingCompany(settings *SettingCompany) {

	s := m.UnmarshalCompanySettings(settings)

	if _, ok := s["profile"]; ok {
		var agencyProfile ProfileAgencyDetails
		err := json.Unmarshal(*s["profile"], &agencyProfile)
		if err != nil {
			panic(err)
		}
		settings.Profile = &agencyProfile

		// s2 := m.UnmarshalSettings(settings.Profile)
		// if _, ok2 := s2["company"]; ok2 {
		// 	var company Company
		// 	err := json.Unmarshal(*s2["company"], &company)
		// 	if err != nil {
		// 		panic(err)
		// 	}
		// 	settings.Profile = &agencyProfile
		// } else {

		// }
	} else {
		settings.Profile = nil
	}

	// if enableInvite, ok := s["enable_invite"]; ok {
	// 	var err error
	// 	settings.EnableInvite, err = strconv.ParseBool(string(*enableInvite))
	// 	if err != nil {
	// 		settings.EnableInvite = false
	// 	}
	// } else {
	// 	settings.EnableInvite = false
	// }

	//fmt.Printf("qqqq1 agencysettings : %v \n", settings)
}

func (m *AgencyRepository) UpdateAgencyStatus(agency *Agency) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update agencies set status = ? where id = ?`, agency.Status, agency.Id)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *AgencyRepository) UpdateAgencyDetail(agency *Agency) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update agencies set agency_details = ? where id = ?`, agency.AgencyDetails.String, agency.Id)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *AgencyRepository) UpdateAgencySettingsJson(agencyId int, settingsJson string) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update agencies set settings = ? where id = ?`, settingsJson, agencyId)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *AgencyRepository) UpdateAgencySettings(agencyId int, settings *AgencySettings) error {

	/*
		ormDb := m.GetConnection()

		err := ormDb.Exec(`update agencies set settings = ? where id = ?`, settings.SettingsJson, agencyId)

		if err.Error != nil {
			return err.Error
		}

		return nil

	*/

	return m.UpdateAgencySettingsJson(agencyId, settings.SettingsJson)
}

func (m *AgencyRepository) UpdateAgencyBookings3MonthsCounters() {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
	INSERT INTO agencies_stats (agency_id, num_bookings_3months, created_at)
	select agency_id, count(*), now() from bookings 
	where status = 5 and product_type_id=1
	and   paid_at > (now() - interval '90 day')
	group by agency_id
	ON CONFLICT (agency_id) 
	DO 
	UPDATE SET 
	num_bookings_3months = EXCLUDED.num_bookings_3months,
	updated_at = now()
	`)

	if err.Error != nil {
		log.Printf("%s \n", err.Error)
	}

	return
}

func (m *AgencyRepository) CreateAgencyAndUser(agency *Agency, agencyInviteCode *AgencyInviteCode, user *User) error {

	ormDb := m.GetConnection()

	trn := ormDb.Begin()

	fmt.Println("AgencyRepository 1")

	errDb := trn.Create(agency)

	if errDb.Error != nil {
		trn.Rollback()
		fmt.Println("AgencyRepository -> CreateAgencyAndUser -> create agency", errDb.Error)
		return errDb.Error
	}

	if agency.AgencySettingsParams != nil {

		errDb = trn.Exec(`update agencies set settings = ? where id = ?`, agency.AgencySettingsParams.SettingsJson, agency.Id)

		if errDb.Error != nil {
			trn.Rollback()
			fmt.Println("AgencyRepository -> CreateAgencyAndUser -> update agency settings", errDb.Error)
			return errDb.Error
		}
	}

	agencyInviteCode.AgencyId = agency.Id
	agencyInviteCode.Code = utils.GenerateInviteCode(agency.Id)

	fmt.Println("AgencyRepository 1.5")

	errDb = trn.Create(agencyInviteCode)

	if errDb.Error != nil {
		trn.Rollback()
		fmt.Println("AgencyRepository -> CreateAgencyAndUser -> create agencyInviteCode", errDb.Error)
		return errDb.Error
	}

	user.AgencyId = agency.Id

	fmt.Println("AgencyRepository 2")

	errDb = trn.Create(user)

	if errDb.Error != nil {
		trn.Rollback()
		fmt.Println("AgencyRepository -> CreateAgencyAndUser -> create user", errDb.Error)
		return errDb.Error
	}

	return trn.Commit().Error
}
