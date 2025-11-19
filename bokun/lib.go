package bokun

import (
	"encoding/json"
	"fmt"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
	"sync"
	"time"

	roomresutils "roomres/utils"
)

const MultiTour_ProviderId = 24

type BokunApiClient struct {
	Settings *BokunApiSettings
	// CommissionProvider    models.ICommissionProvider
	RepositoryFactory     *repository.RepositoryFactory
	ProviderLogRepository repository.IProviderlogRepository
	// ExchangeRateRepository repository.IExchangeRateRepository

	Log roomresutils.ILog
}

type BokunApiSettings struct {
	AccessKey   string `json:"AccessKey"`
	SecretKey   string `json:"SecretKey"`
	ApiEndPoint string `json:"ApiEndPoint"`
	Language    string `json:"Language"`
	Currency    string `json:"Currency"`

	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`
}

func NewBokunApiBookingProvider(context *rrcontext.Context) *BokunApiClient {
	settingStr := context.Profile.GetVariableValueOrEmpty(repository.BokunSettingsEnum)

	c := NewBokunApiBookingProviderByDbProfile(settingStr, context.Log)

	c.RepositoryFactory = context.RepositoryFactory
	c.ProviderLogRepository = c.RepositoryFactory.CreateProviderlogRepository()
	// c.ExchangeRateRepository = c.RepositoryFactory.CreateExchangeRateRepository()

	return c
}

func NewBokunApiBookingProviderByDbProfile(settingStr string, log roomresutils.ILog) *BokunApiClient {

	settings := &BokunApiSettings{}

	err := json.Unmarshal([]byte(settingStr), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s\n", settingStr)
		fmt.Println(err)
	}

	client := &BokunApiClient{
		Settings: settings,
		Log:      log,
	}

	return client
}

func (m *BokunApiClient) GetProviderName() string {
	return "BokunApi"
}

func (m *BokunApiClient) CreateHttpHeaders(method, path string) map[string]string {
	dateStr := GetDateTimeString()
	signature := GenerateSignature(m.Settings.AccessKey, m.Settings.SecretKey, dateStr, method, path)
	return map[string]string{
		"Content-Type":      "application/json",
		"Accept":            "application/json",
		"X-Bokun-AccessKey": m.Settings.AccessKey,
		"X-Bokun-Date":      dateStr,
		"X-Bokun-Signature": signature,
	}
}

func (m *BokunApiClient) SearchRequest(searchRequests []*ActivityQuery) *ActivitySearchResponse {

	// searchRequests := getRequestByCountry(searchRequest)
	if len(searchRequests) == 0 {
		return &ActivitySearchResponse{
			Error: fmt.Errorf("Invalid request"),
		}
	}

	tourTypes := []string{}
	tourLengths := []string{}

	for _, filter := range searchRequests[0].FacetFilters {
		if filter.Name == "tourTypes" {
			tourTypes = filter.Values
		} else if filter.Name == "tourLengths" {
			tourLengths = filter.Values
		}
	}

	var wg sync.WaitGroup

	results := []*ActivitySearchResponse{}

	searchActivity := func(searchRequest *ActivityQuery) {
		err, response := m.SearchActivity(searchRequest)

		if err != nil {
			results = append(results, &ActivitySearchResponse{
				Error: err,
			})
			wg.Done()
		} else {
			results = append(results, &ActivitySearchResponse{
				Result: response,
			})
			wg.Done()
		}
	}

	for _, request := range searchRequests {
		wg.Add(1)
		go searchActivity(request)
	}
	wg.Wait()

	candidateItems := []*SearchResultItem{}

	finalResult := &ActivitySearchResponse{
		Result: &SearchResultsDto{
			Items:     []*SearchResultItem{},
			TotalHits: 0,
			HasMore:   false,
		},
	}

	hasMore := false
	finalResult.Result.TermFacets = &TermFacets{
		Country: &CommonEntry{
			Entries:       []*Entry{},
			SortedEntries: []*Entry{},
		},
		City: &CommonEntry{
			Entries:       []*Entry{},
			SortedEntries: []*Entry{},
		},
	}
	for _, resultItem := range results {
		if resultItem.Error == nil {
			//filter zero prices
			for _, item := range resultItem.Result.Items {
				if item.Price == 0 {
					continue
				}
				if !isNotRequestOn(item.Title) {
					continue
				}
				if !isNotSpecialGuide(item.Title) {
					continue
				}
				if len(tourTypes) > 0 {
					foundMatch := false
					for _, tourType := range tourTypes {
						if IsMatchTourType(tourType, item.Excerpt) {
							foundMatch = true
							break
						}
					}

					if !foundMatch {
						continue
					}
				}

				if len(tourLengths) > 0 {
					tourLength := item.Fields.DurationWeeks*7 + item.Fields.DurationDays
					foundMatch := false
					for _, t := range tourLengths {
						if IsMatchTourLength(t, tourLength) {
							foundMatch = true
							break
						}
					}

					if !foundMatch {
						continue
					}
				}

				candidateItems = append(candidateItems, item)
			}

			finalResult.Result.TotalHits += resultItem.Result.TotalHits
			if resultItem.Result.TotalHits > searchRequests[0].Page*searchRequests[0].PageSize {
				hasMore = true
			}

			if len(resultItem.Result.TermFacets.Country.Entries) > 0 {
				country := resultItem.Result.TermFacets.Country.Entries[0].Term
				finalResult.Result.TermFacets.Country.Entries = append(finalResult.Result.TermFacets.Country.Entries, resultItem.Result.TermFacets.Country.Entries...)
				finalResult.Result.TermFacets.Country.SortedEntries = append(finalResult.Result.TermFacets.Country.SortedEntries, resultItem.Result.TermFacets.Country.SortedEntries...)
				for _, entity := range resultItem.Result.TermFacets.City.Entries {
					entity.Other = country
					finalResult.Result.TermFacets.City.Entries = append(finalResult.Result.TermFacets.City.Entries, entity)
				}
				for _, entity := range resultItem.Result.TermFacets.City.SortedEntries {
					entity.Other = country
					finalResult.Result.TermFacets.City.SortedEntries = append(finalResult.Result.TermFacets.City.SortedEntries, entity)
				}
			}
		}
	}

	//filter candidate items
	//before := time.Now()
	finalResult.Result.Items = m.VerifyTours(searchRequests[0], candidateItems)
	finalResult.Result.HasMore = hasMore
	//fmt.Println("Filter time", time.Since(before).Milliseconds())
	return finalResult
}

func (m *BokunApiClient) GetDetailActivity(activityId int) *ActivityDetailResposne {

	err, response := m.GetActivityDetail(activityId)

	if err != nil {
		return &ActivityDetailResposne{
			Error: err,
		}
	}

	return &ActivityDetailResposne{
		Result: response,
	}
}

func (m *BokunApiClient) AddBooking(sessionId string, bookingRequest *ActivityBookingRequest) *CartAddActivityResponse {

	err, response := m.CartAddActivity(&CartAddActivityRequest{
		Body: bookingRequest,
	})
	if err != nil {
		return &CartAddActivityResponse{
			Error: err,
		}
	}

	respStr, _ := json.Marshal(response)
	fmt.Println("AddBooking response", string(respStr))

	//result := m.MappingBookingResponse(response2)

	return &CartAddActivityResponse{
		Result: response,
		Error:  err,
	}
}

func (m *BokunApiClient) MakeBooking(bookingRequest *CheckoutRequest, internalBookingId int) *CheckoutSubmitResponse {
	err, response := m.CheckoutSubmit(&CheckoutSubmitRequest{
		Body: bookingRequest,
	}, internalBookingId)
	if err != nil {
		return &CheckoutSubmitResponse{
			Error: err,
		}
	}

	if response.Booking == nil {
		return &CheckoutSubmitResponse{
			Error: fmt.Errorf("Failed to checkout submit"),
		}
	}

	respStr, _ := json.Marshal(response)
	fmt.Println("Booking response", string(respStr))

	//result := m.MappingBookingResponse(response2)

	return &CheckoutSubmitResponse{
		Result: response,
		Error:  err,
	}
}

func (m *BokunApiClient) UpdateBooking(bookingId string, activityBookingAnswers []*ActivityBookingAnswersDto) error {
	err, bookingStatus := m.GetBookingStatus(&GetBookingStatusQuery{Id: bookingId})

	if err != nil {
		return err
	}

	request := []interface{}{}

	for idx1, activityBooking := range bookingStatus.ActivityBookings {
		for idx, pricingCategoryBooking := range activityBooking.PricingCategoryBookings {
			passengerInfo := pricingCategoryBooking.PassengerInfo
			age := 0
			for _, item := range activityBookingAnswers[idx1].Passengers[idx].PassengerDetails {
				if item.QuestionId == "firstName" {
					passengerInfo.FirstName = item.Values[0]
				} else if item.QuestionId == "lastName" {
					passengerInfo.LastName = item.Values[0]
				} else if item.QuestionId == "passportId" {
					passengerInfo.PassportId = item.Values[0]
				} else if item.QuestionId == "passportExpiry" {
					exp, err := time.Parse(utils.LayoutYYYYMMDD, item.Values[0])
					if err != nil {
						passengerInfo.PassportExpDay = exp.Format("02")
						passengerInfo.PassportExpMonth = exp.Format("01")
						passengerInfo.PassportExpYear = exp.Format("2006")
					}
				} else if item.QuestionId == "nationality" {
					passengerInfo.Nationality = item.Values[0]
				} else if item.QuestionId == "dateOfBirth" {
					dob, err := time.Parse(utils.LayoutYYYYMMDD, item.Values[0])
					if err != nil {
						passengerInfo.DateOfBirth = utils.UnixMilli(dob) ///dob.UnixMilli()
						age = int(time.Since(dob).Hours() / 24 / 365)
					}
				}
			}

			request = append(request, &EditParticipantAction{
				Type:                     "EditParticipantAction",
				ActivityBookingId:        activityBooking.Id,
				PricingCategoryBookingId: pricingCategoryBooking.Id,
				PricingCategoryBooking: &PriceCategoryBooking{
					PassengerInfo: passengerInfo,
					Age:           age,
				},
			})
		}
	}

	return m.EditBooking(request)
}

func isNotRequestOn(title string) bool {
	return !strings.Contains(strings.ToLower(title), "(on request)")
}

func isNotSpecialGuide(title string) bool {
	return !strings.Contains(strings.ToLower(title), "speaking guide")
}

func IsMatchTourLength(code string, len int) bool {
	if len <= 3 {
		return code == "1-3"
	} else if len <= 6 {
		return code == "4-6"
	} else if len <= 9 {
		return code == "7-9"
	} else {
		return code == "10+"
	}
}

func IsMatchTourType(code string, excerpt string) bool {
	excerpt = strings.ReplaceAll(strings.ToLower(excerpt), " ", "")
	if code == "self-drive" {
		return strings.Contains(excerpt, "selfdrive") || strings.Contains(excerpt, "self-drive")
	}
	if code == "city-break" {
		return strings.Contains(excerpt, "citybreak") || strings.Contains(excerpt, "city-break")
	}
	if code == "private-tour" {
		return strings.Contains(excerpt, "privatetour") || strings.Contains(excerpt, "privateroundtrip")
	}

	return false
}
