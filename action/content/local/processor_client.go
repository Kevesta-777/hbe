package local

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"roomres/model/rapid"
	roomresutils "roomres/utils"
	"strconv"
	"time"
)

/*
const (
	RapidBaseUrl = "https://api.ean.com/2.3/"
	GetRegionsURL = "https://api.ean.com/2.4/regions/<regionid>?language=en-US"
)

*/

const (
	RapidBaseUrl  = "https://api.ean.com/v3/"
	GetRegionsURL = "https://api.ean.com/v3/regions/<regionid>?language=en-US&supply_source=expedia"
)

func (m *LocalContentAction) GetAirports() map[string]*rapid.Airport {

	var responseJson = m.SendRequest("airports", []string{"property_ids"})

	fmt.Println(string(responseJson), "qqq")

	//var airportsResponse *rapid.AirportsResponse

	var air map[string]*rapid.Airport

	//var air *rapid.AirportsResponse

	err := json.Unmarshal(responseJson, &air)

	if err != nil {
		fmt.Println("GetAirports ", err)
		return nil
	}

	/*air = map[string]*rapid.Airport{}

	air["ddd"] = &rapid.Airport{PropertyIds:[]string{"dfd", "fdfd"}}

	ddd, _ := json.Marshal(air)

	fmt.Println("ddd", string(ddd))*/

	return air
}

func (m *LocalContentAction) SendRequest(action string, includes []string) []byte {

	var actualUrl = RapidBaseUrl + action

	for i, include := range includes {

		if i == 0 {
			actualUrl += "?"
		} else {
			actualUrl += "&"
		}

		actualUrl += "include=" + include
	}

	actualUrl += "&language=en-US&supply_source=expedia"

	httpClient := roomresutils.NewIntegrationHttp(actualUrl, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	//fmt.Println("Response ", httpResponse.Err, actualUrl, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		fmt.Println("Response Error ", httpResponse.Err, actualUrl, string(httpResponse.ResponseBody))
		return nil
		//log.Fatal(httpResponse.Err)
	}

	return httpResponse.ResponseBody
}

func (m *LocalContentAction) DownloadRegionByIdWithRetries(regionId string, includes []string) (*rapid.Region, string) {

	const maxRetries = 5
	counterTries := 0

	for true {

		counterTries++

		var region, body = m.DownloadRegionById(regionId, includes)

		if region == nil && counterTries < maxRetries {

			time.Sleep(time.Millisecond * 1000)
			continue
		}

		return region, body
	}

	return nil, ""
}

func (m *LocalContentAction) DownloadRegionById(regionId string, includes []string) (*rapid.Region, string) {

	var getRegionsUrl = GetRegionsURL

	for _, include := range includes {
		getRegionsUrl += "&include=" + include
	}

	actualUrl := roomresutils.MultiReplace(getRegionsUrl, "<regionid>", regionId)

	httpClient := roomresutils.NewIntegrationHttp(actualUrl, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Println("Response Error", regionId, httpResponse.Err)
		return nil, ""
		//log.Fatal(httpResponse.Err)
	}

	body := httpResponse.ResponseBody

	//fmt.Printf("response %s /  %s \n", actualUrl, body)

	var region *rapid.Region

	err := json.Unmarshal(body, &region)

	if err != nil {
		fmt.Printf("response %s /  %s \n", actualUrl, body)
		fmt.Println("Response Error", regionId, err)
		return nil, ""
		//log.Fatal(err)
	}

	return region, string(body)
}

func (m *LocalContentAction) CreateHttpHeaders() map[string]string {

	Api_Key := "5sd023tt9vgotd64dj6qp18gf"
	Shared_Secret := "e1u00i4g8f3cj"
	timestamp := time.Now().Unix()
	hash := sha512.New()
	io.WriteString(hash, Api_Key+Shared_Secret+strconv.FormatInt(timestamp, 10))
	authHeaderValue := "EAN APIKey=" + Api_Key + ",Signature=" + hex.EncodeToString(hash.Sum(nil)) + ",timestamp=" + strconv.FormatInt(timestamp, 10)

	return map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		// "Accept-Encoding":     "gzip",
		"Authorization":       authHeaderValue,
		"Customer-Ip":         "1.1.1.1",
		"Customer-Session-Id": "test",
		"User-Agent":          "test user agent",
	}
}
