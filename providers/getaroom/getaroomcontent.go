package getaroom

import (
	"net/http"
	"io/ioutil"
	"fmt"
	"time"
	"encoding/json"
)

var PROPERTY_CONTENT_URL string = "https://supply.integration2.testaroom.com/hotel/api/properties/"
var ApiKey string = "96ab6bf1-edf6-5e2f-b957-9df5f5cb0f59"
var Token string = "e2eea6cd-5ff1-5ebb-b648-2d13d53c47e9"

func (m *GetaroomClient) GetPropertyInformation(propertyId string) {
	
	SupplyEndPoint:= PROPERTY_CONTENT_URL + propertyId + ".json?api_key=" + ApiKey + "&auth_token=" + Token
	client := &http.Client{
		Timeout: time.Second * 10,
	}
	req, _ := http.NewRequest("GET", SupplyEndPoint, nil)
	req.SetBasicAuth(ApiKey, Token)
	resp, error := client.Do(req)
	if error!=nil {
		fmt.Printf("\nGet Property Information Error %s\n", error)
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	var property Property
	parsingError := json.Unmarshal(body, &property)
	fmt.Printf("\nParsin error=====>%s\n",parsingError)

	test_string,_ := json.Marshal(property)
	fmt.Printf("\nProperty Information ====> \n%s\n", test_string)
	
}
