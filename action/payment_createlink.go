package action

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"roomres/model"
	"roomres/repository"
	"strconv"
	"strings"
)

const STRIPE_CREATE_PRODUCT_URL = "https://api.stripe.com/v1/products"
const STRIPE_CREATE_PRICE_URL = "https://api.stripe.com/v1/prices"
const STRIPE_CREATE_PAYMENTLINK_URL = "https://api.stripe.com/v1/payment_links"

func (m *AgentAction) GeneratePaymentLink(req *model.PaymentLinkRequest) *model.PaymentLinkResponse {

	//token := m.Context.Profile.GetVariableValueOrEmpty(repository.StripeApiKeyEnum)
	token := m.Context.GetVariableValueOrEmpty(req.Currency, repository.StripeApiKeyEnum)

	// create a product
	product := m.CreateProduct(token, req.Name, req.Logo, req.Description)

	if len(product.Id) == 0 {
		return &model.PaymentLinkResponse{
			Url: "",
		}
	}

	// create a price
	price := m.CreatePrice(token, req.Currency, product.Id, req.Amount)

	if len(price.Id) == 0 {
		return &model.PaymentLinkResponse{
			Url: "",
		}
	}

	// create a paymentlink
	paymentlink := m.CreatePaymentLink(token, price.Id)

	if len(paymentlink.Url) == 0 {
		return &model.PaymentLinkResponse{
			Url: "",
		}
	}

	return &model.PaymentLinkResponse{
		Url: paymentlink.Url,
	}
}

func (m *AgentAction) CreateProduct(token, name, image, description string) *model.ProductResponse {

	formData := url.Values{
		"name":      []string{name},
		"images[0]": []string{image},
	}

	if description != "" {
		formData["description"] = []string{description}
	}

	client := &http.Client{}
	r, _ := http.NewRequest("POST", STRIPE_CREATE_PRODUCT_URL, strings.NewReader(formData.Encode()))
	r.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Add("Authorization", "Bearer "+token)

	resp, err := client.Do(r)
	fmt.Println(resp)

	// check request status
	if err != nil {
		return &model.ProductResponse{
			Id: "",
		}
	}
	defer resp.Body.Close()

	product := model.ProductResponse{}
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return &model.ProductResponse{
			Id: "",
		}
	}

	err = json.Unmarshal([]byte(body), &product)

	return &model.ProductResponse{
		Id: product.Id,
	}
}

func (m *AgentAction) CreatePrice(token, currency, product_id string, amount int) *model.PriceResponse {

	formData := url.Values{
		"product":     []string{product_id},
		"unit_amount": []string{strconv.Itoa(amount)},
		"currency":    []string{currency},
	}

	client := &http.Client{}
	r, _ := http.NewRequest("POST", STRIPE_CREATE_PRICE_URL, strings.NewReader(formData.Encode()))
	r.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Add("Authorization", "Bearer "+token)

	resp, err := client.Do(r)
	fmt.Println(resp)

	// check request status
	if err != nil {
		return &model.PriceResponse{
			Id: "",
		}
	}
	defer resp.Body.Close()

	price := model.PriceResponse{}
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return &model.PriceResponse{
			Id: "",
		}
	}

	err = json.Unmarshal([]byte(body), &price)

	return &model.PriceResponse{
		Id: price.Id,
	}
}

func (m *AgentAction) CreatePaymentLink(token, price_id string) *model.PaymentLinkResponse {

	formData := url.Values{
		"line_items[0][price]":    []string{price_id},
		"line_items[0][quantity]": {"1"},
	}

	client := &http.Client{}
	r, _ := http.NewRequest("POST", STRIPE_CREATE_PAYMENTLINK_URL, strings.NewReader(formData.Encode()))
	r.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Add("Authorization", "Bearer "+token)

	resp, err := client.Do(r)
	fmt.Println(resp)

	// check request status
	if err != nil {
		return &model.PaymentLinkResponse{
			Url: "",
		}
	}
	defer resp.Body.Close()

	payment := model.PaymentLinkResponse{}
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return &model.PaymentLinkResponse{
			Url: "",
		}
	}

	err = json.Unmarshal([]byte(body), &payment)

	return &model.PaymentLinkResponse{
		Url: payment.Url,
	}
}
