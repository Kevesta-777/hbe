package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/utils"
	"strconv"
	"time"
)

const (
	numOfThreads = 210
)

func main() {

	autocompleteIds := ReadAutoCompleteIds()
	searchDates := GenerateSearchDates(30)

	//fmt.Printf("%v %v", autocompleteIds, searchDates)

	tests := GenerateTests(autocompleteIds, searchDates)

	/*for _, test := range tests {

		fmt.Printf("%d %s %s\n", test.AutoCompleteId, test.SearchDates.CheckIn.Format(utils.LayoutYYYYMMDD), test.SearchDates.CheckOut.Format(utils.LayoutYYYYMMDD))
	}
	*/

	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(tests), func(i, j int) { tests[i], tests[j] = tests[j], tests[i] })

	RunTests(tests)

}

func RunTests(tests []*SearchPayload) {

	closableChannel := utils.NewClosableChannel()

	testCounter := 0
	maxRequests := numOfThreads
	if maxRequests > len(tests) {
		maxRequests = len(tests)
	}

	time1 := time.Now()

	fmt.Printf("Start %s \n", time.Now().Format(time.RFC3339))

	for testCounter < maxRequests {
		go SearchRequestBatchChannel(closableChannel, tests[testCounter])

		time.Sleep(time.Millisecond * 500)

		testCounter++
	}

	responses := []*SearchPayloadResponse{}

	for testCounter < len(tests) {

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*SearchPayloadResponse))
			}
		case <-time.After(time.Second * 100):
			break
		}

		avgResponseTime := 0.0
		avgHotels := 0.0
		valid := true
		counter := 0

		for i := 0; i < len(responses); i++ {

			//if len(responses) - i < 10 {

			var response = responses[i]

			if response == nil {
				valid = false
			} else {

				avgResponseTime += response.TimeSecs
				avgHotels += float64(response.Hotels)
				counter++
			}
			//}
		}

		if counter > 0 {
			avgResponseTime /= float64(counter)
			avgHotels /= float64(counter)
		}

		if testCounter%50 == 0 {

			time2 := time.Now()

			testsPerSec := float64(len(responses)) / time2.Sub(time1).Seconds()

			fmt.Printf("STATS %d / %d / %.4f/ %.4f / %s/ %.6f \n", testCounter, len(responses), avgResponseTime, avgHotels, valid, testsPerSec)
		}

		if testCounter < len(tests) {
			go SearchRequestBatchChannel(closableChannel, tests[testCounter])
			testCounter++
		}
	}

}

func SearchRequestBatchChannel(closableChannel *utils.ClosableChannel, searchPayload *SearchPayload) {

	defer func() {
		if err := recover(); err != nil {

			fmt.Printf("test error %v", err)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := SearchRequest(searchPayload)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func GenerateTests(autocompleteIds []int, searchDates []*SearchDates) []*SearchPayload {

	tests := []*SearchPayload{}

	for _, id := range autocompleteIds {

		for _, item := range searchDates {

			tests = append(tests, &SearchPayload{
				AutoCompleteId: id,
				SearchDates:    item,
			})
		}
	}

	return tests
}

func GenerateSearchDates(num int) []*SearchDates {

	dates := []*SearchDates{}

	now := time.Now().AddDate(0, 0, 60)

	for i := 0; i < num; i++ {

		checkIn := now.AddDate(0, 0, i*5)
		checkOut := checkIn.AddDate(0, 0, i%3+1)

		dates = append(dates, &SearchDates{CheckIn: checkIn, CheckOut: checkOut})
	}

	return dates
}

func ReadAutoCompleteIds() []int {

	results := []int{}

	file, err := os.Open("/Users/dmitrymarenkin/Downloads/destinations.csv")

	defer file.Close()

	if err != nil {
		fmt.Print("error opening destination file")
	}

	r := csv.NewReader(file)

	counter := 0

	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		//fmt.Println(record)

		if counter > 0 {

			autocompleteId, err := strconv.Atoi(record[0])

			if err != nil {
				log.Fatal(err)
			}

			results = append(results, autocompleteId)
		}

		counter++
	}

	return results
}

type SearchDates struct {
	CheckIn  time.Time
	CheckOut time.Time
}

type SearchPayload struct {
	AutoCompleteId int

	SearchDates *SearchDates
}

type SearchPayloadResponse struct {
	TimeSecs float64
	Valid    bool
	Hotels   int
}

type WebResponse struct {
	Body *models.SearchResponse `json:"body"`
}

func SearchRequest(searchPayload *SearchPayload) *SearchPayloadResponse {

	var request *model.SearchRequest

	template := `{"recommendationOnly":false,"userId":503,"agencyId":1,"autocompleteId":7222,"hotelFilterId":0,"packaging":true,"checkIn":"23-Jul-2020","checkOut":"24-Jul-2020","maxPrice":0,"minPrice":0,"starRatings":[],"sortType":"","pageIndex":0,"pageSize":0,"rooms":[{"adults":2,"children":0,"childages":[]}]}`

	err := json.Unmarshal([]byte(template), &request)

	if err != nil {
		fmt.Printf("%s\n", err)
	}

	request.AutocompleteId = searchPayload.AutoCompleteId
	request.CheckIn = searchPayload.SearchDates.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	request.CheckOut = searchPayload.SearchDates.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	//fmt.Printf("%v \n", *request)

	httpClient := utils.NewIntegrationHttp(
		"https://sam045jz07.execute-api.ap-southeast-2.amazonaws.com/rrwebapi-prod/v2/hotel/search",
		map[string]string{
			"content-type":  "application/json",
			"authorization": "Bearer eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJpc3MiOiJodHRwczovL2FwaS5yb29tLXJlcy5jb20vdjEvYXV0aC9sb2dpbiIsImlhdCI6MTU5MDA1NjU4MSwiZXhwIjoxNTkwNjYxMzgxLCJuYmYiOjE1OTAwNTY1ODEsImp0aSI6IkdsUkh3RlZCWE5JN0pYYmsiLCJzdWIiOjUwM30.5XCqSqra5rSt2q5dOYpzcA7gu9NETVQilA-CvcGmyZA",
		})

	requestData, err := json.Marshal(request)

	if err != nil {
		fmt.Printf("request error %s", err)
	}

	time1 := time.Now()

	responseData, errResponse := httpClient.Send(requestData)

	//fmt.Printf("%s \n", responseData)

	time2 := time.Now()

	timeDiff := time2.Sub(time1).Seconds()

	if errResponse != nil {
		return &SearchPayloadResponse{
			TimeSecs: timeDiff,
			Valid:    false,
		}
	}

	var searchResponse *WebResponse

	errResponse = json.Unmarshal(responseData, &searchResponse)

	if errResponse != nil {
		return &SearchPayloadResponse{
			TimeSecs: timeDiff,
			Valid:    false,
		}
	}

	if searchResponse.Body != nil && searchResponse.Body.Body != nil {

		return &SearchPayloadResponse{
			TimeSecs: timeDiff,
			Valid:    false,
			Hotels:   len(searchResponse.Body.Body),
		}

	}

	return &SearchPayloadResponse{
		TimeSecs: timeDiff,
		Valid:    false,
	}
}
