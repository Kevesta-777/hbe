package utils

import (
	b64 "encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"roomres/api/model"
)

func GetStripeInfo(code string, stripeApiKey string) (*model.StripeInfo, error) {
	client := &http.Client{}
	r, _ := http.NewRequest("GET", fmt.Sprintf("https://api.stripe.com/v1/charges/%s", code), nil)

	basicAuth := b64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", stripeApiKey, "")))
	r.Header.Add("Authorization", "Basic "+basicAuth)

	resp, err := client.Do(r)
	fmt.Println(resp)

	// check request status
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := &model.StripeInfo{}
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal([]byte(body), &result)

	if err != nil {
		return nil, err
	}

	return result, nil
}
