package action

import (
	b64 "encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"roomres/api/model"
	repository2 "roomres/repository"
)

func (m *BookingAction) GetStripeInfo(code string, profileId int) (*model.StripeInfo, error) {
	profile := m.ProfileRepository.Get(profileId, true)
	stripeApi := profile.GetVariableValueOrEmpty(repository2.StripeApiKeyEnum)

	client := &http.Client{}
	r, _ := http.NewRequest("GET", fmt.Sprintf("https://api.stripe.com/v1/charges/%s", code), nil)

	basicAuth := b64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", stripeApi, "")))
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
