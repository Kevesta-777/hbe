package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"

	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/charge"
	"github.com/stripe/stripe-go/v74/paymentintent"
)

func (m *PaymentAction) GetStatementSuffix(itineraryId int, firstName, lastName string) string {

	if itineraryId == 0 {

		if firstName == "" && lastName == "" {
			return ""
		}

		_, statementSuffix := utils.GenerateStatementDescriptionAndSuffix(
			"Room-Res.com",
			"",
			fmt.Sprintf("%s %s", lastName, firstName))

		return statementSuffix
	}

	var itineraryBasic = m.BookingItineraryRepository.GetBasic(itineraryId)

	if itineraryBasic == nil {
		return ""
	}

	_, statementSuffix := utils.GenerateStatementDescriptionAndSuffix("Room-Res.com", "ID", itineraryBasic.Code)

	return statementSuffix
}

func (m *PaymentAction) CreatePaymentIndent(request *model.StripePaymentRequest) (*model.StripeCheckoutData, error) {
	stripeSecretKey := m.Context.Profile.Variables[repository.StripeApiKeyEnum].Value

	stripe.Key = stripeSecretKey

	// requestThreeDSecure := "any"
	var paymentMethod string = ""

	if request.PaymentMethod != "" {
		paymentMethod = request.PaymentMethod
	} else if request.CcId > 0 {
		paymentMethodData := m.GetPaymentMethod(request.CcId)
		paymentMethod = paymentMethodData.ReferenceId
	}

	params := &stripe.PaymentIntentParams{
		Amount:             stripe.Int64(int64(request.Amount * 100)),
		Currency:           stripe.String(request.Currency),
		PaymentMethodTypes: []*string{stripe.String("card")},
		PaymentMethod:      &paymentMethod,
		CaptureMethod:      stripe.String(string(stripe.PaymentIntentCaptureMethodManual)),
		PaymentMethodOptions: &stripe.PaymentIntentPaymentMethodOptionsParams{
			// Card: &stripe.PaymentIntentPaymentMethodOptionsCardParams{
			// 	RequestThreeDSecure: &requestThreeDSecure,
			// },
			CardPresent: &stripe.PaymentIntentPaymentMethodOptionsCardPresentParams{
				RequestIncrementalAuthorizationSupport: stripe.Bool(true),
			},
		},
	}

	statementSuffix := m.GetStatementSuffix(request.ItineraryId, request.FirstName, request.LastName)

	if statementSuffix != "" {
		params.StatementDescriptorSuffix = &statementSuffix
	}

	if request.AgencyId > 0 {
		agencyStripe := m.EnsureAgencyStripeAccount(request.AgencyId, false)
		params.Customer = &agencyStripe.Id
	}

	ret, err := paymentintent.New(params)
	if err != nil {
		return nil, err
	}

	// fmt.Println("stripeSecretKey", stripeSecretKey, ret.ID)
	// str, _ := json.Marshal(ret)
	// fmt.Println("status", string(str))

	return &model.StripeCheckoutData{
		ClientSecret: ret.ClientSecret,
		Status:       string(ret.Status),
		NextAction:   ret.NextAction,
	}, nil
}

func (m *PaymentAction) CreatePaymentIndentPublic(request *model.StripePaymentRequestPublic) (*model.StripeCheckoutData, error) {
	merchpageClient := m.MerchpageClientRepository.GetByGuid(request.Uuid)
	if merchpageClient == nil {
		return nil, fmt.Errorf("Wrong page guid")
	}

	agency := m.AgencyRepository.Get(merchpageClient.AgencyId)
	profile := m.ProfileRepository.Get(agency.ProfileId, true)

	stripeSecretKey := profile.Variables[repository.StripeApiKeyEnum].Value

	stripe.Key = stripeSecretKey

	var paymentMethod string = request.PaymentMethod

	params := &stripe.PaymentIntentParams{
		Amount:             stripe.Int64(int64(request.Amount * 100)),
		Currency:           stripe.String(request.Currency),
		PaymentMethodTypes: []*string{stripe.String("card")},
		PaymentMethod:      &paymentMethod,
		CaptureMethod:      stripe.String(string(stripe.PaymentIntentCaptureMethodManual)),
		PaymentMethodOptions: &stripe.PaymentIntentPaymentMethodOptionsParams{
			// Card: &stripe.PaymentIntentPaymentMethodOptionsCardParams{
			// 	RequestThreeDSecure: &requestThreeDSecure,
			// },
			CardPresent: &stripe.PaymentIntentPaymentMethodOptionsCardPresentParams{
				RequestIncrementalAuthorizationSupport: stripe.Bool(true),
			},
		},
	}

	agencyStripe := m.EnsureAgencyStripeAccount(agency.Id, false)
	params.Customer = &agencyStripe.Id

	ret, err := paymentintent.New(params)
	if err != nil {
		return nil, err
	}

	// fmt.Println("stripeSecretKey", stripeSecretKey, ret.ID)
	// str, _ := json.Marshal(ret)
	// fmt.Println("status", string(str))

	return &model.StripeCheckoutData{
		ClientSecret: ret.ClientSecret,
		Status:       string(ret.Status),
		NextAction:   ret.NextAction,
	}, nil
}

func (m *PaymentAction) UpdatePaymentIndent(paymentIntentId string, changeMetaCode string) (string, error) {
	stripeSecretKey := m.Context.Profile.Variables[repository.StripeApiKeyEnum].Value
	stripe.Key = stripeSecretKey
	pi, err := paymentintent.Get(
		paymentIntentId,
		nil,
	)

	if err != nil {
		return "", err
	}

	if pi.LatestCharge == nil {
		return "", err
	}

	//update payment charge
	params := &stripe.ChargeParams{}
	params.AddMetadata("bookingId", changeMetaCode)
	charge.Update(
		pi.LatestCharge.ID,
		params,
	)

	return pi.LatestCharge.ID, nil
}
