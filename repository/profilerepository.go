package repository

import (
	"sync"
)

// MARKET SPECIFIC LOGIC
var (
	profileCurrencies map[int]string = map[int]string{1: "AUD", 2: "USD", 3: "NZD", 4: "INR"}
)

func GetProfileCurrencyCode(profileId int) string {

	if value, ok := profileCurrencies[profileId]; ok {
		return value
	}

	return profileCurrencies[1]
}

type Profile struct {
	Id                int    `gorm:"primary_key;column:id"`
	Name              string `gorm:"column:name"`
	CurrencyCode      string `gorm:"column:currency_code"`
	HotelCodeTemplate string `gorm:"column:hotel_code_template"`

	Variables map[int]*ProfileVariable `gorm:"-"`
}

func (m *Profile) TableName() string {
	return "profile"
}

func (m *Profile) GetVariableValueOrEmpty(variableEnum int) string {

	return m.GetVariableValueOrDefault(variableEnum, "")
}

func (m *Profile) GetVariableValueOrDefault(variableEnum int, defaulValue string) string {

	if m.Variables != nil {

		if variable, ok := m.Variables[variableEnum]; ok {
			return variable.Value
		}
	}

	return defaulValue
}

type ProfileVariable struct {
	ProfileId  int    `gorm:"column:profile_id"`
	VariableId int    `gorm:"column:variable_id"`
	Value      string `gorm:"column:value"`
}

func (m *ProfileVariable) TableName() string {
	return "profile_variable"
}

const (
	//MARKET SPECIFIC LOGIC
	ProfileIdAuEnum int = 1
	ProfileIdUsEnum int = 2
	ProfileIdNzEnum int = 3
	ProfileIdInEnum int = 4

	EanCidEnum       int = 1
	EanApiKeyEnum    int = 2
	EanSecretKeyEnum int = 3

	EanPkgCidEnum       int = 4
	EanPkgApiKeyEnum    int = 5
	EanPkgSecretKeyEnum int = 6

	AgodaSiteIdEnum int = 7
	AgodaApiKeyEnum int = 8

	GtaSiteIdEnum int = 9
	GtaApiKeyEnum int = 10
	GtaEmailEnum  int = 11

	HbApiKeyEnum    int = 12
	HbSecretKeyEnum int = 13

	JacUserNameEnum int = 14
	JacPasswordEnum int = 15

	ProfileCurrencyEnum int = 16

	StripeApiKeyEnum     int = 17
	StripeApiVersionEnum int = 18

	ProfileCountryEnum int = 19

	AgodaPaymentEnum int = 20

	DotwSettingsEnum int = 21

	EanSettingsEnum    int = 22
	EanPkgSettingsEnum int = 23

	TASettingsEnum int = 24

	StripePublicApiKyEnum int = 25

	EnettSettingsEnum int = 26

	WebbedSettingsEnum int = 27

	RestelSettingsEnum int = 28

	HotelDoSettingsEnum int = 29

	DerbySettingsEnum int = 30

	HolidayTaxisSettingsEnum int = 31

	BookingcomSettingsEnum int = 32

	EanrSettingsEnum int = 48 //33

	RapidSettingsEnum int = 49 //34

	AttractionSettingsEnum int = 35

	HotelBedsSettingsEnum int = 36

	BasedFolderPathEnum int = 37

	UnicaSettingEnum int = 39

	WebSiteUrlEnum int = 40

	GetARoomSettingsEnum int = 41

	CarRentalSettingsEnum int = 42

	HotelCollectSettingsEnum int = 43

	PoaCompanyInfoEnum int = 44

	BokunSettingsEnum int = 45

	RsaDataPublicKeyEnum int = 46

	RsaDataPrivateKeyEnum int = 47

	DotwPromoSettingsEnum int = 50

	DirectSupplierSettingsEnum int = 51

	PoaSenderInfoEnum int = 52

	ProvidersExcludedByDefaultEnum int = 54

	AgodaSettingsEnum int = 55

	MultitourSettingEnum int = 56

	ReconciliationEmailsEnum int = 57

	DidaSettingsEnum int = 58

	SocialNetworkSettingEnum int = 59

	ApiUrlEnum int = 60

	ZohoApiConnectionEnum = 61

	DirectSupplierPromoSettingsEnum int = 62
)

type IProfileRepository interface {
	Get(id int, loadVariables bool) *Profile
	List(loadVariables bool) []*Profile
	Map(loadVariables bool) map[int]*Profile
	ListProfileVariables(profileId int) []*ProfileVariable
	GetVariable(profileId, variableId int) *ProfileVariable
	GetVariableOrDefault(profileId, variableId int, defaultValue string) *ProfileVariable
	GetVariableOrEmpty(profileId, variableId int) *ProfileVariable
}

type ProfileRepository struct {
	BaseRepository
}

func NewProfileRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProfileRepository {

	rep := &ProfileRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProfileRepository) Get(id int, loadVariables bool) *Profile {

	ormDb := m.GetConnection()

	var profile Profile

	if ormDb.First(&profile, id).RecordNotFound() {
		return nil
	} else {
		if loadVariables {
			m.LoadProfileVariables(&profile)
		}
		return &profile
	}
}

func (m *ProfileRepository) List(loadVariables bool) []*Profile {

	ormDb := m.GetConnection()

	var profiles []*Profile

	ormDb.Find(&profiles)

	var wg sync.WaitGroup

	for i, _ := range profiles {

		profile := profiles[i]

		wg.Add(1)

		go func() {
			defer wg.Done()

			m.LoadProfileVariables(profile)

		}()
	}

	wg.Wait()

	return profiles
}

func (m *ProfileRepository) Map(loadVariables bool) map[int]*Profile {

	profiles := map[int]*Profile{}

	for _, profile := range m.List(loadVariables) {
		profiles[profile.Id] = profile
	}

	return profiles
}

func (m *ProfileRepository) LoadProfileVariables(profile *Profile) {

	profile.Variables = map[int]*ProfileVariable{}

	variables := m.ListProfileVariables(profile.Id)

	for _, variable := range variables {

		profile.Variables[variable.VariableId] = variable
	}
}

func (m *ProfileRepository) ListProfileVariables(profileId int) []*ProfileVariable {

	ormDb := m.GetConnection()

	var variables []*ProfileVariable

	ormDb.Where(
		"profile_id=?",
		profileId).Find(&variables)

	return variables
}

func (m *ProfileRepository) GetVariable(profileId, variableId int) *ProfileVariable {

	ormDb := m.GetConnection()

	var variables []*ProfileVariable

	ormDb.Where(
		"profile_id=? and variable_id=?",
		profileId, variableId).Find(&variables)

	if len(variables) > 0 {
		return variables[0]
	}

	return nil
}

func (m *ProfileRepository) GetVariableOrDefault(profileId, variableId int, defaultValue string) *ProfileVariable {

	var profileVariable = m.GetVariable(profileId, variableId)

	if profileVariable == nil {
		return &ProfileVariable{
			ProfileId:  profileId,
			VariableId: variableId,
			Value:      defaultValue,
		}
	}

	return profileVariable
}

func (m *ProfileRepository) GetVariableOrEmpty(profileId, variableId int) *ProfileVariable {
	return m.GetVariableOrDefault(profileId, variableId, "")
}
