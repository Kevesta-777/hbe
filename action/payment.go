package action

import (
	"fmt"
	"math"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"

	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/client"
)

type PaymentAction struct {
	Context *rrcontext.Context

	EnettClient *utils.EnettClient

	PaymentMethodRepository    repository.IPaymentMethodRepository
	AgencyRepository           repository.IAgencyRepository
	ProfileRepository          repository.IProfileRepository
	UserRepository             repository.IUserRepository
	BookingRepository          repository.IBookingRepository
	BookingItineraryRepository repository.IBookingItineraryRepository
	RefundRepository           repository.IRefundRepository
	RefundLogRepository        repository.IRefundLogRepository
	MerchpageClientRepository  repository.IMerchpageClientRepository
	UserTransactionAction      *UserTransactionAction
}

func NewPaymentAction(context *rrcontext.Context) *PaymentAction {

	var enettClient *utils.EnettClient

	if context.Profile != nil {

		if value := context.Profile.GetVariableValueOrEmpty(repository.EnettSettingsEnum); value != "" {

			enettClient = utils.NewEnettClient(
				value,
				context.Log)
		}
	}

	return &PaymentAction{
		Context: context,

		EnettClient: enettClient,

		PaymentMethodRepository:    context.RepositoryFactory.CreatePaymentMethodRepository(),
		AgencyRepository:           context.RepositoryFactory.CreateAgencyRepository(),
		ProfileRepository:          context.RepositoryFactory.CreateProfileRepository(),
		UserRepository:             context.RepositoryFactory.CreateUserRepository(),
		BookingRepository:          context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository: context.RepositoryFactory.CreateBookingItineraryRepository(),
		RefundRepository:           context.RepositoryFactory.CreateRefundRepository(),
		RefundLogRepository:        context.RepositoryFactory.CreateRefundLogRepository(),
		MerchpageClientRepository:  context.RepositoryFactory.CreateMerchpageClientRepository(),

		UserTransactionAction: NewUserTransactionAction(context),
	}
}

func (m *PaymentAction) GetPaymentMethods(request *model.PaymentMethodRequest) *model.PaymentMethodResponse {

	fmt.Printf("------ %v \n", request)

	return &model.PaymentMethodResponse{
		PaymentOptions: m.ListPaymentMethodCodes(request.AgencyId, request.UserId),
	}
}

func (m *PaymentAction) ListPaymentMethodCodes(agencyId int, userId int) []string {

	agency := m.AgencyRepository.Get(agencyId)

	enettEcn := m.AgencyRepository.GetSettings(agencyId).EnettEcn

	paymentMethodCodes := []string{"cc"}

	if agency.ProfileId == repository.ProfileIdIN {
		paymentMethodCodes = []string{}
	}

	if agency.SettingsCheckPaymentOnAccount() {
		paymentMethodCodes = append(paymentMethodCodes, "poa")
	}

	// disable enett payment method
	return paymentMethodCodes

	fmt.Printf("%s, %b", enettEcn, agency.AllowUserPermissions)

	if enettEcn != "" {

		if !agency.EnettRefundOnly {

			user := m.UserRepository.Get(userId)

			fmt.Printf("\n %v", enettEcn, user.PermissionObject)

			if !agency.AllowUserPermissions || user.CheckPermission(repository.UserPermissionAllowUseEnett) {

				paymentMethodCodes = append(paymentMethodCodes, "enett")
			}
		}
	}

	return paymentMethodCodes
}

func (m *PaymentAction) CreateStripeClient() *client.API {
	sc := &client.API{}
	sc.Init(m.Context.Profile.GetVariableValueOrEmpty(repository.StripeApiKeyEnum), nil)
	return sc
}

func (m *PaymentAction) CreateEnettClientByProfileId(profileId int) *utils.EnettClient {

	return m.CreateEnettClientByProfile(m.Context.Profiles[profileId])
}

func (m *PaymentAction) CreateEnettClientByProfile(profile *repository.Profile) *utils.EnettClient {

	if value := profile.GetVariableValueOrEmpty(repository.EnettSettingsEnum); value != "" {

		return utils.NewEnettClient(
			value,
			m.Context.Log)
	}

	return nil
}

func (m *PaymentAction) CreateStripeClientByProfileId(profileId int) *client.API {

	return m.CreateStripeClientByProfile(m.Context.Profiles[profileId])
}

func (m *PaymentAction) CreateStripeClientByProfile(profile *repository.Profile) *client.API {
	sc := &client.API{}
	sc.Init(profile.GetVariableValueOrEmpty(repository.StripeApiKeyEnum), nil)
	return sc
}

func (m *PaymentAction) GetPaymentMethod(id int) *repository.PaymentMethod {
	return m.PaymentMethodRepository.Get(id)
}

func (m *PaymentAction) EnsureAgencyStripeAccount(agencyId int, checkStripe bool) *repository.AgencyStripe {

	agencyStripe := m.AgencyRepository.GetSettings(agencyId).AgencyStripe

	sc := m.CreateStripeClient()

	if agencyStripe != nil && checkStripe {

		_, err := sc.Customers.Get(agencyStripe.Id, nil)

		if err != nil {
			agencyStripe = nil
		}
	}

	if agencyStripe == nil {

		agency := m.AgencyRepository.Get(agencyId)

		params := &stripe.CustomerParams{
			Email: &agency.Email,
		}

		params.Metadata = map[string]string{
			"agencyId": strconv.Itoa(agencyId),
			"name":     agency.Name,
		}

		customer, err := sc.Customers.New(params)

		if err != nil {
			panic(err)
		}

		agencyStripe = &repository.AgencyStripe{Id: customer.ID}

		agencySettings := m.AgencyRepository.GetSettings(agencyId)
		agencySettings.AgencyStripe = agencyStripe

		m.AgencyRepository.SaveSettings(agencySettings)
	}

	return agencyStripe
}

func (m *PaymentAction) CreatePaymentMethodWithStripe(agencyId int, token string) (*repository.PaymentMethod, error) {

	agencyStripe := m.EnsureAgencyStripeAccount(agencyId, true)

	sc := m.CreateStripeClient()

	params := &stripe.CardParams{
		Customer: &agencyStripe.Id,
		Token:    &token,
	}

	cd, err := sc.Cards.New(params)

	if err != nil {
		return nil, err
	}

	return &repository.PaymentMethod{
		ReferenceId: cd.ID,
		CardType:    m.GetCardTypeByBrand(string(cd.Brand)),
		CardDigits:  cd.Last4,
		ExpMonth:    strconv.Itoa(int(cd.ExpMonth)),
		ExpYear:     strconv.Itoa(int(cd.ExpYear)),
	}, nil
}

func (m *PaymentAction) GetCardTypeByBrand(brand string) string {

	switch brand {
	case "Visa":
		return "VISA"
	case "American Express":
		return "AMEX"
	case "MasterCard":
		return "MASTER"
	}

	return brand
}

func (m *PaymentAction) RegisterPaymentMethod(user *repository.User, paymentMethod *repository.PaymentMethod) *repository.PaymentMethod {

	users := m.UserRepository.ListByAgencyId(user.AgencyId)
	userIds := []int{}

	for _, user := range users {
		userIds = append(userIds, user.Id)
	}

	return m.RegisterPaymentMethodCustom(user, paymentMethod, userIds)
}

func (m *PaymentAction) RegisterPaymentMethodAdmins(user *repository.User, paymentMethod *repository.PaymentMethod) *repository.PaymentMethod {

	users := m.UserRepository.ListByAgencyId(user.AgencyId)
	userIds := []int{}

	for _, user := range users {
		if user.IsAdmin() {
			userIds = append(userIds, user.Id)
		}
	}

	return m.RegisterPaymentMethodCustom(user, paymentMethod, userIds)
}

func (m *PaymentAction) RegisterPaymentMethodCustom(user *repository.User, paymentMethod *repository.PaymentMethod, userIds []int) *repository.PaymentMethod {

	paymentMethods := m.PaymentMethodRepository.ListByAgencyId(user.AgencyId)

	if len(paymentMethods) == 0 {
		paymentMethod.Default = 1
	}

	paymentMethod.AgencyId = user.AgencyId
	paymentMethod.UserId = user.Id
	//paymentMethod.CreatedAt = time.Now()
	//paymentMethod.UpdatedAt = time.Now()

	paymentMethod.Provider = "stripe"

	paymentMethod.PaymentMethodData = &repository.PaymentMethodData{Permissions: userIds}

	return m.PaymentMethodRepository.Save(paymentMethod)
}

/*
$user = $paymentMethod->user;
$paymentMethod->default = !$this->hasPaymentMethods($user);
// By default we want to add all users in the agencies as users for this card
$userIds = (array)$this->getAgencyUsers($user->agency);
$userIds[] = $user->id;
$paymentMethod->perms = array_unique($userIds);
$paymentMethod->provider = $this->getCreditCardProvider();
if ($paymentMethod->save()) {
	return $paymentMethod;
}
return false;




'visa' => 'VISA',
'mastercard' => 'MASTER',
//'amex' => 'AMEX',
'american express' => 'AMEX',


"Visa", "American Express", "MasterCard", "Discover"
// "JCB", "Diners Club"

CardType          string             `gorm:"column:card_type"`
CardDigits        string             `gorm:"column:card_digits"`
ExpMonth          string             `gorm:"column:exp_month"`
ExpYear           string             `gorm:"column:exp_year"`
Default           int                `gorm:"column:default"`
CreatedAt         time.Time          `gorm:"column:created_at"`
UpdatedAt         time.Time          `gorm:"column:updated_at"`
Provider          string             `gorm:"column:provider"`




Address1      string       `json:"address_line1"`
Address1Check Verification `json:"address_line1_check"`
Address2      string       `json:"address_line2"`
Brand         CardBrand    `json:"brand"`
CVCCheck      Verification `json:"cvc_check"`
CardCountry   string       `json:"country"`
City          string       `json:"address_city"`
Country       string       `json:"address_country"`
Currency      Currency     `json:"currency"`
Customer      *Customer    `json:"customer"`
Default       bool         `json:"default_for_currency"`
Deleted       bool         `json:"deleted"`

// Description is a succinct summary of the card's information.
//
// Please note that this field is for internal use only and is not returned
// as part of standard API requests.
Description string `json:"description"`

DynLastFour string      `json:"dynamic_last4"`
Fingerprint string      `json:"fingerprint"`
Funding     CardFunding `json:"funding"`
ID          string      `json:"id"`

// IIN is the card's "Issuer Identification Number".
//
// Please note that this field is for internal use only and is not returned
// as part of standard API requests.
IIN string `json:"iin"`

// Issuer is a bank or financial institution that provides the card.
//
// Please note that this field is for internal use only and is not returned
// as part of standard API requests.
Issuer string `json:"issuer"`

LastFour           string             `json:"last4"`
Meta               map[string]string  `json:"metadata"`
Month              uint8              `json:"exp_month"`
Name               string             `json:"name"`
Recipient          *Recipient         `json:"recipient"`
State              string             `json:"address_state"`
ThreeDSecure       *ThreeDSecure      `json:"three_d_secure"`
TokenizationMethod TokenizationMethod `json:"tokenization_method"`
Year               uint16             `json:"exp_year"`
Zip                string             `json:"address_zip"`
ZipCheck           Verification       `json:"address_zip_check"`

*/

func (m *PaymentAction) AdjustAmount(amount float32) int64 {
	mult := float32(100.00)
	return int64(math.Round(float64(amount * mult)))
}

func (m *PaymentAction) CreateCharge(
	agencyId int,
	cardToken string,
	amount float32,
	currency string,
	capture bool,
	statementDescription string,
	statementSuffix string,
	changeMetaCode string,
) (chargeToken string, err error) {

	agencyStripe := m.EnsureAgencyStripeAccount(agencyId, false)

	sc := m.CreateStripeClient()
	amount2 := m.AdjustAmount(amount)

	params := &stripe.ChargeParams{
		Customer: &agencyStripe.Id,
		Source: &stripe.PaymentSourceSourceParams{
			Token: &cardToken,
		},
		Currency: &currency,
		Amount:   &amount2,
		Capture:  &capture,
		//StatementDescriptor:       &statementDescription,
		StatementDescriptorSuffix: &statementSuffix,
	}

	params.Metadata = map[string]string{
		"bookingId": changeMetaCode,
	}

	charge, err := sc.Charges.New(params)

	return charge.ID, err
}

func (m *PaymentAction) CaptureInternal(sc *client.API, chargeId string) (referenceId string, err error, chargedAmount int64) {
	chargeDetail, err := sc.Charges.Get(chargeId, nil)
	if err != nil {
		return "", err, 0
	}

	if chargeDetail.PaymentIntent != nil {
		// params := &stripe.PaymentIntentCaptureParams{
		// 	// AmountToCapture: stripe.Int64(chargeDetail.Amount),
		// }
		_, err := sc.PaymentIntents.Capture(chargeDetail.PaymentIntent.ID, nil)

		if err != nil {
			return "", err, 0
		}

		return chargeDetail.ID, nil, chargeDetail.Amount
	} else {
		charge, err := sc.Charges.Capture(chargeId, nil)

		if err != nil {
			return "", err, 0
		}

		return charge.ID, nil, charge.Amount
	}
}

func (m *PaymentAction) Capture(chargeId string) (referenceId string, err error, chargedAmount int64) {
	sc := m.CreateStripeClient()
	return m.CaptureInternal(sc, chargeId)
}

func (m *PaymentAction) CaptureUsingProfile(profileId int, chargeId string) (referenceId string, err error, chargedAmount int64) {
	sc := m.CreateStripeClientByProfileId(profileId)

	return m.CaptureInternal(sc, chargeId)
}

func (m *PaymentAction) Release(chargeId string) {

}

func (m *PaymentAction) EnettProcessDebitRequest(debitRequest *utils.EnettDebitRequest) *utils.EnettDebitResponse {

	return m.EnettClient.ProcessDebitRequest(debitRequest)
}
