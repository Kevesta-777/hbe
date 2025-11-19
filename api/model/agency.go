package model

import (
	"database/sql"
	"roomres/model"
	"roomres/repository"
	"time"
)

type AgencyShort struct {
	Id        int    `json:"id" gorm:"primary_key;column:id"`
	Status    int    `json:"status" gorm:"column:status"`
	ProfileId int    `json:"profileId" gorm:"column:profile_id"`
	Name      string `json:"name" gorm:"column:name"`
}

func (AgencyShort) TableName() string {
	return "agencies"
}

type Agency struct {
	Id             int    `json:"id" gorm:"column:id"`
	Status         int    `json:"status" gorm:"column:status"`
	Name           string `json:"name" gorm:"column:name"`
	Email          string `json:"email" gorm:"column:email"`
	AgencySettings int    `json:"agencySettings" gorm:"column:agency_settings"`

	ProfileId            int    `json:"profileId" gorm:"column:profile_id"`
	AgencyBuyingGroupId  int    `json:"agencyBuyingGroupId" gorm:"column:agency_buying_group_id"`
	MarketingChannelId   int    `json:"marketingChannelId" gorm:"column:marketing_channel_id"`
	ProfileName          string `json:"profileName" gorm:"-"`
	AffiliateProfileId   int    `json:"affiliateProfileId" gorm:"column:affiliate_profile_id"`
	AffiliateProfileName string `json:"affiliateProfileName" gorm:"-"`

	ResetDisabledAt     time.Time     `json:"resetDisabledAt" gorm:"column:reset_disabled_at"`
	AgencyId            int           `json:"agencyId" gorm:"column:agency_id"`
	AgencyTypeId        sql.NullInt64 `json:"agencyTypeId" gorm:"column:agency_type_id"`
	AgencyType          string        `json:"agencyType" gorm:"column:agencytype"`
	AcquisitionSourceId int           `json:"acquisitionSourceId" gorm:"column:acquisition_source_id"`

	State                string `json:"state" gorm:"column:state"`
	Suburb               string `json:"suburb" gorm:"column:suburb"`
	Country              string `json:"country" gorm:"column:country"`
	PostCode             string `json:"postcode" gorm:"column:postcode"`
	Address1             string `json:"address1" gorm:"column:address1"`
	Address2             string `json:"address2" gorm:"column:address2"`
	Phone                string `json:"phone" gorm:"column:phone"`
	AffiliateProfile     string `json:"affilateprofile" gorm:"column:affilateprofile"`
	NumBookings3Months   int    `json:"num_bookings_3months" gorm:"column:num_bookings_3months"`
	AgentCounts          int    `json:"agent_counts" gorm:"column:agent_counts"`
	LeadAgent            string `json:"lead_agent" gorm:"column:lead_agent"`
	AcquiringSource      string `json:"referral" gorm:"column:referral"`
	Notes                string `json:"notes" gorm:"column:notes"`
	EnettRefundOnly      bool   `json:"enettRefundOnly" gorm:"column:enett_refund_only"`
	AllowUserPermissions bool   `json:"allowUserPermissions" gorm:"column:allow_user_permissions"`
	IsDeferred           bool   `json:"is_deferred" gorm:"-"`
	AgencyLogo           string `json:"logo_url" gorm:"column:logo_url"`

	FinanceContact sql.NullString `json:"financeContact" gorm:"column:finance_contact"`
	FinanceEmail   sql.NullString `json:"financeEmail" gorm:"column:finance_email"`

	IsGdsIntegration         int  `json:"isGdsIntegration" gorm:"-"`
	IsItineraryHotelCode     int  `json:"isItineraryHotelCode" gorm:"-"`
	IsAgentNameOnVoucher     int  `json:"isAgentNameOnVoucher" gorm:"-"`
	IsNoNamesOnVoucher       int  `json:"isNoNamesOnVoucher" gorm:"-"`
	IsDeferredPayment        int  `json:"isDeferredPayment" gorm:"-"`
	IsPoa                    int  `json:"isPoa" gorm:"-"`
	IsUseAvatarOnVoucher     int  `json:"isUseAvatarOnVoucher" gorm:"-"`
	CreditLimit              int  `json:"creditLimit" gorm:"-"`
	CreditDeferLimit         int  `json:"creditDeferLimit" gorm:"-"`
	IsUseAgencyLogoOnVoucher int  `json:"isUseAgencyLogoOnVoucher" gorm:"-"`
	Activated                bool `json:"activated" gorm:"-"`

	ActivationEmail *model.Email `json:"activationEmail" gorm:"-"`

	EnettECN             string `json:"eNettECN" gorm:"column:enett_ecn"`
	SaveCC               bool   `json:"saveCC" gorm:"column:save_cc"`
	NewCCAllAgents       bool   `json:"newCCAllAgents" gorm:"column:new_cc_all_agents"`
	AgentAccessOwnCC     bool   `json:"agentAccessOwnCC" gorm:"column:agent_access_own_cc"`
	AgentsSeeAllBookings bool   `json:"agentsSeeAllBookings" gorm:"column:agents_see_all_bookings"`
	EnableInvite         bool   `json:"enableInvite" gorm:"column:enable_invite"`

	Profile *repository.ProfileAgencyDetails `json:"profile"`
}

type AgencyForWrite struct {
	Id                  int    `json:"id" gorm:"column:id"`
	Status              int    `json:"status" gorm:"column:status"`
	Name                string `json:"name" gorm:"column:name"`
	AgencySettings      int    `gorm:"column:agency_settings"`
	ProfileId           int    `json:"profileId" gorm:"column:profile_id"`
	AffiliateProfileId  int    `json:"affiliateProfileId" gorm:"column:affiliate_profile_id"`
	AgencyBuyingGroupId int    `json:"agencyBuyingGroupId" gorm:"column:agency_buying_group_id"`
	MarketingChannelId  int    `json:"marketingChannelId" gorm:"column:marketing_channel_id"`

	AgencyTypeId         sql.NullInt64 `json:"agencyTypeId" gorm:"column:agency_type_id"`
	EnettRefundOnly      bool          `json:"enettRefundOnly" gorm:"column:enett_refund_only"`
	AllowUserPermissions bool          `json:"allowUserPermissions" gorm:"column:allow_user_permissions"`
	State                string        `json:"state" gorm:"column:state"`
	Country              string        `json:"country" gorm:"column:country"`
}

type AgencyOperationSetting struct {
	AgencyId                 int `json:"agencyId" gorm:"-"`
	IsGdsIntegration         int `json:"isGdsIntegration" gorm:"-"`
	IsItineraryHotelCode     int `json:"isItineraryHotelCode" gorm:"-"`
	IsAgentNameOnVoucher     int `json:"isAgentNameOnVoucher" gorm:"-"`
	IsNoNamesOnVoucher       int `json:"isNoNamesOnVoucher" gorm:"-"`
	IsDeferredPayment        int `json:"isDeferredPayment" gorm:"-"`
	IsUseAvatarOnVoucher     int `json:"isUseAvatarOnVoucher" gorm:"-"`
	IsUseAgencyLogoOnVoucher int `json:"isUseAgencyLogoOnVoucher" gorm:"-"`

	AgentsSeeAllBookings bool `json:"agentsSeeAllBookings"`
	EnableInvite         bool `json:"enableInvite"`
}

type AgencyPaymentDetail struct {
	AgencyId            int `json:"agencyId" gorm:"-"`
	PoaLimit            int `json:"poaLimit" gorm:"-"`
	CreditDeferredLimit int `json:"deferredLimit" gorm:"-"`
}

type AgencySearch struct {
	Query      string        `json:"query"`
	Limit      int           `json:"limit"`
	Offset     int           `json:"offset"`
	FilterList *AgencyFilter `json:"filterList"`
}

type AgencyFilter struct {
	ProfileId           int    `json:"profileId"`
	AffiliateProfileId  int    `json:"affiliateProfileId"`
	Status              int    `json:"status"`
	AcquisitionSourceId int    `json:"acquisitionSourceId"`
	CountryState        string `json:"countryState"`
}

type AgencylistPage struct {
	Total      int       `json:"total"`
	Offset     int       `json:"offset"`
	PageSize   int       `json:"pageSize"`
	AgencyList []*Agency `json:"agencyList"`
}

type AgencyListShortPage struct {
	Total      int            `json:"total"`
	Offset     int            `json:"offset"`
	PageSize   int            `json:"pageSize"`
	AgencyList []*AgencyShort `json:"agencyList"`
}

type AgencyPaymentReset struct {
	AgencyId        int       `json:"agencyId" gorm:"agency_id"`
	ResetDisabledAt time.Time `json:"resetDisabledAt" gorm:"reset_disabled_at"`
}

type AgencyPaymentResetRequest struct {
	AgencyId  int  `json:"agencyId"`
	ResetFlag bool `json:"resetFlag"`
}

func (AgencyPaymentReset) TableName() string {
	return "agency_payment_reset"
}

type AgencyType struct {
	AgencyTypeId int    `json:"agencyTypeId" gorm:"agency_type_id"`
	AgencyType   string `json:"agencyType" gorm:"agency_type"`
}

type AgencyBuyingGroup struct {
	Id              int    `json:"id" gorm:"id"`
	BuyingGroupName string `json:"BuyingGroupName" gorm:"buying_group_name"`
}

type MarketingChannel struct {
	Id          int    `json:"id" gorm:"id"`
	ChannelName string `json:"ChannelName" gorm:"channel_name"`
}

type AgencyTypelistPage struct {
	Total          int           `json:"total"`
	Offset         int           `json:"offset"`
	PageSize       int           `json:"pageSize"`
	AgencyTypeList []*AgencyType `json:"agencyTypeList"`
}

// EmailIsAvailableRequest
type EmailIsAvailableRequest struct {
	AgencyId int      `json:"agencyId"`
	Emails   []string `json:"emails"`
}

// EmailStatus
type EmailStatus struct {
	UserId     int    `json:"userId" gorm:"column:id"`
	Email      string `json:"email" gorm:"column:email"`
	Username   string `json:"-" gorm:"column:username"`
	AgencyId   int    `json:"-" gorm:"column:agency_id"`
	Agencyname string `json:"-" gorm:"column:agencyname"`
	Status     int    `json:"-" gorm:"column:status"`
}

// EmailIsAvailableResponse
type EmailIsAvailableResponse struct {
	Response [][]string
}

// DeactiveAvailableAgentRequest
type DeactiveAvailableAgentRequest struct {
	AgencyId int   `json:"agencyId"`
	UserIds  []int `json:"userIds"`
}

type AgencyForFileImport struct {
	AgencyRecord *Agency
	RootUser     *User

	RegisterationStatus bool
}
type AgenciesRegisterRequest struct {
	Agencies []*AgencyRegister `json:"agencies"`
}

type AgencyRegister struct {
	AgencyRecord *Agency
	RootUser     *User
	LogoUrl      string `json:"logoUrl"`
}

type AgenciesRegisterResponse struct {
	AgencyItems []*AgencyRegisterItem
}

type AgencyRegisterItem struct {
	AgencyRecord        *Agency
	RootUser            *User
	LogoUrl             string `json:"logoUrl"`
	Registered          bool
	ActivationEmailSent bool
}

type AgentsForFileImport struct {
	Agent *User

	RegisterationStatus bool
	AgentStatus         int
	DifferentAgency     string
	Status              int
}
type AgentsRegisterRequest struct {
	Agents   []*User `json:"agents"`
	AgencyId int     `json:"agencyId"`
}
type AgentsRegisterResponse struct {
	AgentItems []*AgentRegisterItem
}

type AgentRegisterItem struct {
	User                *User
	Registered          bool
	ActivationEmailSent bool
}

type UpdateAgentToActivateRequest struct {
	UserId    int    `json:"userId"`
	AgencyId  int    `json:"agencyId"`
	Status    int    `json:"status"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
}

type UpdateAgentToActivateResponse struct {
	Result bool `json:"result"`
	Status int  `json:"status"`
}

type AgencyPoaData struct {
	Id             int            `json:"id"`
	FinanceContact sql.NullString `json:"financeContact"`
	FinanceEmail   sql.NullString `json:"financeEmail"`
}

type AgencyForWritePaymentDetail struct {
	Id               int `json:"id"`
	CreditLimit      int `json:"credit_limit"`
	CreditDeferLimit int `json:"credit_defer_limit"`
}

type CreditLimitReportRecord struct {
	Id                   int     `json:"id"`
	Name                 string  `json:"name"`
	CreditLimit          float32 `json:"credit_limit"`
	CreditDeferLimit     float32 `json:"credit_defer_limit"`
	DeferredTotal        float32 `json:"deferred_total"`
	DeferredExpediaTotal float32 `json:"deferred_expedia_total"`
	PoaInvoiceTotal      float32 `json:"poa_invoice_total"`
	PoaInvoiceNrfTotal   float32 `json:"poa_nrf_invoice_total"`
	PoaFutureTotal       float32 `json:"poa_future_total"`
	PoaNrfFutureTotal    float32 `json:"poa_nrf_future_total"`
}
