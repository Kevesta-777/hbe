package main

import (
	"encoding/json"
	"fmt"
	"log"

	stripe "github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/client"
)

const (
	StripePk         string = "sk_test_4GCs0JDKajd4zhioCN8P0GCv"
	StripeCustomerId string = "cus_DW5YqCVT1igX9S"
	StripeCardId     string = "card_1D8ZZUFPvh2XGKyjKo6NiiwQ"
)

func main() {

	TestCardCapture()
	//TestCardCharge()
	//TestCardCreation()
	//TestFindCustomer()
	//TestCreateCustomer()
	//TestAccountStripe()
}

func TestCardCapture() {

	sc := &client.API{}
	sc.Init(StripePk, nil)

	charge, err := sc.Charges.Capture("ch_1D8ZjyFPvh2XGKyjpWnHNtFE", nil)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n %v", charge)

	//ch_1D8ZjyFPvh2XGKyjpWnHNtFE
	//ch_1D8ZjyFPvh2XGKyjpWnHNtFE

}

func TestCardCharge() {

	sc := &client.API{}
	sc.Init(StripePk, nil)

	params := &stripe.ChargeParams{
		Customer: StripeCustomerId,
		Source: &stripe.SourceParams{
			Token: StripeCardId,
		},
		Currency:  "AUD",
		Amount:    1000,
		NoCapture: true,
		Statement: "Test test test",
	}

	params.Meta = map[string]string{
		"bookingId": "34534545",
	}

	charge, err := sc.Charges.New(params)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n %v", charge)

	//ch_1D8ZjyFPvh2XGKyjpWnHNtFE

}

func TestCardCreation() {

	sc := &client.API{}
	sc.Init(StripePk, nil)

	params := &stripe.CardParams{
		Customer: StripeCustomerId,
		Name:     "test test",
		Number:   "4242424242424242",
		Month:    "12",
		Year:     "21",
		CVC:      "234",
	}

	cd, err := sc.Cards.New(params)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n %v", cd)

}

func TestCreateCustomer() {

	sc := &client.API{}

	sc.Init(StripePk, nil)

	params := &stripe.CustomerParams{
		Email: "test@test.com",
	}

	params.Meta = map[string]string{
		"agencyId": "233",
		"name":     "test test test",
	}

	cus, err := sc.Customers.New(params)

	if err == nil {
		fmt.Printf("\n %v", cus)
	} else {
		log.Panic(err)
	}

	//stripe.Key = StripePk
}

func TestFindCustomer() {

	sc := &client.API{}
	sc.Init(StripePk, nil)

	cus, _ := sc.Customers.Get("cus_DW5YqCVT1igX9S", nil)

	fmt.Printf("\n %v", cus)
}

type AccountSettingStripe struct {
	StripeId string `json:"id"`
}

type AccountSettings struct {
	StripeRaw            json.RawMessage       `json:"stripe"`
	AccountSettingStripe *AccountSettingStripe `json:"-"`
}

func TestAccountStripe() {

	var accountSettings map[string]*json.RawMessage

	json.Unmarshal([]byte(accountSettingsStr), &accountSettings)

	fmt.Printf("%v", accountSettings)

	var accountSettingStripe AccountSettingStripe

	json.Unmarshal(*accountSettings["stripe"], &accountSettingStripe)

	fmt.Printf("%v", accountSettingStripe)

	accountSettingStripe.StripeId = "qqq"

	a, _ := json.Marshal(accountSettingStripe)
	b := json.RawMessage(a)
	accountSettings["stripe"] = &b

	data, _ := json.Marshal(accountSettings)

	fmt.Printf("\n %s", string(data))

}

var (
	accountSettingsStr string = `{"bio": "", "logo": "{\"filepath\":\"agency\\/1\\/logo.png\",\"lastModified\":1479375501,\"url\":\"https:\\/\\/s3-ap-southeast-2.amazonaws.com\\/content-room-res\\/sdcsdcsdc334fev.png\"}", "notes": "", "stripe": {"id": "cus_DW5YqCVT1igX9S"}, "profile": {"w9": {"ein": "", "ssn": "123-45-6789", "name": "asdsad", "state": "CO", "suburb": "asdasd", "address": "asdasd", "country": "AI", "postcode": "33434", "tax_class": "C", "tax_other": "", "business_name": "asdasd", "tax_class_llc": "", "exempt_fatca_code": "asdasd", "exempt_payee_code": "adasd"}, "bank": {"name": "wewef", "state": "CT", "swift": "344444444", "suburb": "sfsdfsdf", "address": "sdfsdf", "country": "AG", "postcode": "343434", "account_no": "sdsdfsdf", "payment_method": "Wire Transfer"}, "company": {"name": "", "phone": "8434926025", "state": "SC", "suburb": "Little River", "address": "450 E Highway 90", "website": "memberservicesgroup.com", "postcode": "29566", "iata_code": "", "group_name": "", "agency_trade_name": "Member Services Group", "registered_company_no": "Member Services Group Inc"}}, "save_cc": false, "referral": "", "enable_invite": false, "new_cc_all_agents": false, "agent_access_own_cc": true, "agent_access_has_own_cc": true, "agents_see_all_bookings": false}`
)
