package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	model "roomres/model/externalapi"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const (
	baseAPIURL = "http://localhost:8090/v2/api"
)

type LoginResponse struct {
	Token  string      `json:"token"`
	Agency interface{} `json:"agency"`
}

var token string

func Login(t *testing.T, loginPayload *model.ExternalAPIAuthRequest) string {
	apiLoginURL := fmt.Sprintf("%s/login", baseAPIURL)

	loginPayloadBytes, err := json.Marshal(loginPayload)
	if err != nil {
		t.Fatalf("Error marshaling login payload: %v", err)
	}

	loginReq, err := http.NewRequest(http.MethodPost, apiLoginURL, bytes.NewBuffer(loginPayloadBytes))
	if err != nil {
		t.Fatalf("Error creating login request: %v", err)
	}
	loginReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	loginResp, err := client.Do(loginReq)
	if err != nil {
		t.Fatalf("Error sending login request: %v", err)
	}
	defer loginResp.Body.Close()

	assert.Equal(t, http.StatusOK, loginResp.StatusCode, "Unexpected status code for login request")

	loginBody, err := io.ReadAll(loginResp.Body)
	if err != nil {
		t.Fatalf("Error reading login response body: %v", err)
	}

	var loginResponse LoginResponse
	err = json.Unmarshal(loginBody, &loginResponse)
	if err != nil {
		t.Fatalf("Error unmarshaling login response body: %v", err)
	}

	t.Logf("LoginBody response: %s", string(loginBody))
	return loginResponse.Token
}

func pullBookingIdsByCheckInPost(t *testing.T, token string) {
	apiPostBookingIdsURL := fmt.Sprintf("%s/pullBookingsIdsByCheckIn", baseAPIURL)
	datePayload := &model.BookingsSearch{
		FromDate: "2023-12-01",
		ToDate:   "2025-01-20",
	}
	datePayloadBytes, err := json.Marshal(datePayload)
	if err != nil {
		t.Fatalf("Error marshaling date payload: %v", err)
	}
	getBookingIdsReq, err := http.NewRequest(http.MethodPost, apiPostBookingIdsURL, bytes.NewBuffer(datePayloadBytes))
	if err != nil {
		t.Fatalf("Error creating pullBookingIdsByCheckInPost request: %v", err)
	}

	getBookingIdsReq.Header.Set("Authorization", "Bearer "+token)
	getBookingIdsReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	getBookingIdsResp, err := client.Do(getBookingIdsReq)
	if err != nil {
		t.Fatalf("Error sending pullBookingIdsByCheckInPost request: %v", err)
	}
	defer getBookingIdsResp.Body.Close()

	assert.Equal(t, http.StatusOK, getBookingIdsResp.StatusCode, "Unexpected status code for GetBookingIds request")

	getBookingIdsBody, err := io.ReadAll(getBookingIdsResp.Body)
	if err != nil {
		t.Fatalf("Error reading pullBookingIdsByCheckInPost response body: %v", err)
	}

	if len(getBookingIdsBody) == 0 {
		t.Fatalf("pullBookingIdsByCheckInPost response body is empty")
	}

	t.Logf("pullBookingIdsByCheckInPost response body : %s", string(getBookingIdsBody))
}
func pullBookingIdsByCheckInGet(t *testing.T, token string) {

	apiGetBookingIdsURL := fmt.Sprintf("%s/pullBookingsIdsByCheckIn?from=2023-12-01&to=2025-01-20", baseAPIURL)

	parsedUrl, err := url.Parse(apiGetBookingIdsURL)
	if err != nil {
		t.Fatal(err)
	}

	queryParams := parsedUrl.Query()

	from := queryParams.Get("from")
	to := queryParams.Get("to")

	datePayload := &model.BookingsSearch{
		FromDate: from,
		ToDate:   to,
	}
	datePayloadBytes, err := json.Marshal(datePayload)
	if err != nil {
		t.Fatalf("Error marshaling date payload: %v", err)
	}
	getBookingIdsReq, err := http.NewRequest(http.MethodGet, apiGetBookingIdsURL, bytes.NewBuffer(datePayloadBytes))
	if err != nil {
		t.Fatalf("Error creating pullBookingIdsByCheckInGet request: %v", err)
	}

	getBookingIdsReq.Header.Set("Authorization", "Bearer "+token)
	getBookingIdsReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	getBookingIdsResp, err := client.Do(getBookingIdsReq)
	if err != nil {
		t.Fatalf("Error sending pullBookingIdsByCheckInGet request: %v", err)
	}
	defer getBookingIdsResp.Body.Close()

	assert.Equal(t, http.StatusOK, getBookingIdsResp.StatusCode, "Unexpected status code for GetBookingIds request")

	getBookingIdsBody, err := io.ReadAll(getBookingIdsResp.Body)
	if err != nil {
		t.Fatalf("Error reading pullBookingIdsByCheckInGet response body: %v", err)
	}

	if len(getBookingIdsBody) == 0 {
		t.Fatalf("pullBookingIdsByCheckInGet response body is empty")
	}

	t.Logf("pullBookingIdsByCheckInGet response body: %s", string(getBookingIdsBody))
}
func pullBookingsIdsByModifiedPost(t *testing.T, token string) {
	apiPostBookingIdsModifiedURL := fmt.Sprintf("%s/pullBookingsIdsByModified", baseAPIURL)
	datePayload := &model.BookingsSearch{
		FromDate: "2023-12-01",
		ToDate:   "2025-01-20",
	}
	datePayloadBytes, err := json.Marshal(datePayload)
	if err != nil {
		t.Fatalf("Error marshaling date payload: %v", err)
	}
	getBookingIdsReq, err := http.NewRequest(http.MethodPost, apiPostBookingIdsModifiedURL, bytes.NewBuffer(datePayloadBytes))
	if err != nil {
		t.Fatalf("Error creating pullBookingsIdsByModifiedPost request: %v", err)
	}

	getBookingIdsReq.Header.Set("Authorization", "Bearer "+token)
	getBookingIdsReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	getBookingIdsResp, err := client.Do(getBookingIdsReq)
	if err != nil {
		t.Fatalf("Error sending pullBookingsIdsByModifiedPost request: %v", err)
	}
	defer getBookingIdsResp.Body.Close()

	assert.Equal(t, http.StatusOK, getBookingIdsResp.StatusCode, "Unexpected status code for GetBookingIds request")

	getBookingIdsBody, err := io.ReadAll(getBookingIdsResp.Body)
	if err != nil {
		t.Fatalf("Error reading pullBookingsIdsByModifiedPost response body: %v", err)
	}

	if len(getBookingIdsBody) == 0 {
		t.Fatalf("GetBookingIds response body is empty")
	}

	t.Logf("pullBookingsIdsByModifiedPost response body:  %s", string(getBookingIdsBody))
}
func pullBookingsIdsByModifiedGet(t *testing.T, token string) {
	apiGetBookingIdsModifiedURL := fmt.Sprintf("%s/pullBookingsIdsByModified?from=2023-12-01&to=2025-01-20", baseAPIURL)

	parsedUrl, err := url.Parse(apiGetBookingIdsModifiedURL)
	if err != nil {
		t.Fatal(err)
	}

	queryParams := parsedUrl.Query()

	from := queryParams.Get("from")
	to := queryParams.Get("to")

	datePayload := &model.BookingsSearch{
		FromDate: from,
		ToDate:   to,
	}
	datePayloadBytes, err := json.Marshal(datePayload)
	if err != nil {
		t.Fatalf("Error marshaling date payload: %v", err)
	}
	getBookingIdsReq, err := http.NewRequest(http.MethodGet, apiGetBookingIdsModifiedURL, bytes.NewBuffer(datePayloadBytes))
	if err != nil {
		t.Fatalf("Error creating pullBookingsIdsByModifiedGet request: %v", err)
	}

	getBookingIdsReq.Header.Set("Authorization", "Bearer "+token)
	getBookingIdsReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	getBookingIdsResp, err := client.Do(getBookingIdsReq)
	if err != nil {
		t.Fatalf("Error sending pullBookingsIdsByModifiedGet request: %v", err)
	}
	defer getBookingIdsResp.Body.Close()

	assert.Equal(t, http.StatusOK, getBookingIdsResp.StatusCode, "Unexpected status code for GetBookingIds request")

	getBookingIdsBody, err := io.ReadAll(getBookingIdsResp.Body)
	if err != nil {
		t.Fatalf("Error reading pullBookingsIdsByModifiedGet response body: %v", err)
	}

	if len(getBookingIdsBody) == 0 {
		t.Fatalf("pullBookingsIdsByModifiedGet response body is empty")
	}

	t.Logf("pullBookingsIdsByModifiedGet response body: %s", string(getBookingIdsBody))
}
func pullGetBookingDetailByIdsPost(t *testing.T, token string) {
	apiGetBookingIdsURL := fmt.Sprintf("%s/pullBookingDetails", baseAPIURL)
	datePayload := &model.SearchBookingDetails{
		BookingId: 78852,
	}
	datePayloadBytes, err := json.Marshal(datePayload)
	if err != nil {
		t.Fatalf("Error marshaling date payload: %v", err)
	}
	getBookingIdsReq, err := http.NewRequest(http.MethodPost, apiGetBookingIdsURL, bytes.NewBuffer(datePayloadBytes))
	if err != nil {
		t.Fatalf("Error creating pullGetBookingDetailByIdsPost request: %v", err)
	}

	getBookingIdsReq.Header.Set("Authorization", "Bearer "+token)
	getBookingIdsReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	getBookingIdsResp, err := client.Do(getBookingIdsReq)
	if err != nil {
		t.Fatalf("Error sending pullGetBookingDetailByIdsPost request: %v", err)
	}
	defer getBookingIdsResp.Body.Close()

	assert.Equal(t, http.StatusOK, getBookingIdsResp.StatusCode, "Unexpected status code for GetBookingIds request")

	getBookingIdsBody, err := io.ReadAll(getBookingIdsResp.Body)
	if err != nil {
		t.Fatalf("Error reading pullGetBookingDetailByIdsPost response body: %v", err)
	}

	if len(getBookingIdsBody) == 0 {
		t.Fatalf("pullGetBookingDetailByIdsPost response body is empty")
	}

	t.Logf("pullGetBookingDetailByIdsPost response body: %s", string(getBookingIdsBody))
}
func pullGetBookingDetailByIdsGet(t *testing.T, token string) {
	apiPullBookingDetailsByIdURL := fmt.Sprintf("%s/pullBookingDetails?bookingId=78687", baseAPIURL)

	parsedUrl, err := url.Parse(apiPullBookingDetailsByIdURL)
	if err != nil {
		t.Fatal(err)
	}

	queryParams := parsedUrl.Query()

	bookingId := queryParams.Get("bookingId")

	datePayloadBytes, err := json.Marshal(bookingId)
	if err != nil {
		t.Fatalf("Error marshaling date payload: %v", err)
	}
	getBookingIdsReq, err := http.NewRequest(http.MethodGet, apiPullBookingDetailsByIdURL, bytes.NewBuffer(datePayloadBytes))
	if err != nil {
		t.Fatalf("Error creating pullBookingsIdsByModifiedGet request: %v", err)
	}

	getBookingIdsReq.Header.Set("Authorization", "Bearer "+token)
	getBookingIdsReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	getBookingIdsResp, err := client.Do(getBookingIdsReq)
	if err != nil {
		t.Fatalf("Error sending pullBookingsIdsByModifiedGet request: %v", err)
	}
	defer getBookingIdsResp.Body.Close()

	assert.Equal(t, http.StatusOK, getBookingIdsResp.StatusCode, "Unexpected status code for GetBookingIds request")

	getBookingIdsBody, err := io.ReadAll(getBookingIdsResp.Body)
	if err != nil {
		t.Fatalf("Error reading pullBookingsIdsByModifiedGet response body: %v", err)
	}

	if len(getBookingIdsBody) == 0 {
		t.Fatalf("pullBookingsIdsByModifiedGet response body is empty")
	}

	t.Logf("pullBookingsIdsByModifiedGet response body: %s", string(getBookingIdsBody))
}

func TestLogin(t *testing.T) {

	sucLoginPayload := &model.ExternalAPIAuthRequest{
		Email:    "polarislee1986@outlook.com",
		Password: "123456",
	}

	token = Login(t, sucLoginPayload)
	if token == "" {
		t.Fatalf("Email : %s Login Failed\n", sucLoginPayload.Email)
	}
}

func TestPullBookingIdsByCheckInPost(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingIds")
	}
	pullBookingIdsByCheckInPost(t, token)
}

func TestPullBookingIdsByCheckInGet(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingIds")
	}
	pullBookingIdsByCheckInGet(t, token)
}
func TestPullBookingsIdsByModifiedPost(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingIds")
	}
	pullBookingsIdsByModifiedPost(t, token)
}

func TestPullBookingsIdsByModifiedGet(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingIds")
	}
	pullBookingsIdsByModifiedGet(t, token)
}

func TestPullGetBookingDetailByIdsPost(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingIds")
	}
	pullGetBookingDetailByIdsPost(t, token)
}

func TestPullGetBookingDetailByIdsGet(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingIds")
	}
	pullGetBookingDetailByIdsGet(t, token)
}

/*
func TestGetBookingDetailsFromId(t *testing.T) {

		bookingId := "78671"
		if token == "" {
			t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingDetailsFromId")
		}
		getBookingDetailsById(t, token, bookingId)
	}

func TestSearchForAvailabilityHotel(t *testing.T) {

		if token == "" {
			t.Fatalf("token is empty, make sure TestLoginAll is run before TestSearchForAvailabilityHotel")
		}
		searchForAvailabilityHotel(t, token)
}

func TestFailedGetBookingIds(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingIds")
	}
	getBookingIdsByCheckIn(t, token)
}
func TestFailedGetBookingDetailsFromId(t *testing.T) {

	bookingId := "78671"
	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestGetBookingDetailsFromId")
	}
	getBookingDetailsById(t, token, bookingId)
}
func TestFailedSearchForAvailabilityHotel(t *testing.T) {

	if token == "" {
		t.Fatalf("token is empty, make sure TestLoginAll is run before TestSearchForAvailabilityHotel")
	}
	searchForAvailabilityHotel(t, token)
}
*/

/*func getBookingDetailsById(t *testing.T, token string, bookingId string) {
	apiGetBookingDetailsURL := "http://localhost:8090/v2/api/getBookingDetails/" + bookingId

	getBookingDetailsReq, err := http.NewRequest(http.MethodPost, apiGetBookingDetailsURL, nil)
	if err != nil {
		t.Fatalf("Error creating GetBookingDetails request: %v", err)
	}

	getBookingDetailsReq.Header.Set("Authorization", "Bearer "+token)
	getBookingDetailsReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	getBookingDetailsResp, err := client.Do(getBookingDetailsReq)
	if err != nil {
		t.Fatalf("Error sending GetBookingDetails request: %v", err)
	}
	defer getBookingDetailsResp.Body.Close()

	assert.Equal(t, http.StatusOK, getBookingDetailsResp.StatusCode, "Unexpected status code for GetBookingDetails request")

	getBookingDetailsBody, err := io.ReadAll(getBookingDetailsResp.Body)
	if err != nil {
		t.Fatalf("Error reading GetBookingDetails response body: %v", err)
	}

	if len(getBookingDetailsBody) == 0 {
		t.Fatalf("GetBookingDetails response body is empty")
	}

	//t.Logf("GetBookingDetails response body: %s", string(getBookingDetailsBody))
}
*/
/*
	func searchForAvailabilityHotel(t *testing.T, token string) {
		apiSearchAvailabilityURL := "http://localhost:8090/v2/api/searchForAvailabilityHotel"
		rooms := []*models.RoomRequest{
			{
				Adults:   2,
				Children: 0,
				Cots:     0,
			},
		}
		searchPayload := &model.SearchForAvailabilityHotelRequest{
			HotelFilterId:  130076,
			CheckIn:        "22-Oct-2024",
			CheckOut:       "23-Oct-2024",
			RequestedRooms: rooms,
		}

		searchPayloadBytes, err := json.Marshal(searchPayload)
		if err != nil {
			t.Fatalf("Error marshaling search payload: %v", err)
		}

		searchReq, err := http.NewRequest(http.MethodPost, apiSearchAvailabilityURL, bytes.NewBuffer(searchPayloadBytes))
		if err != nil {
			t.Fatalf("Error creating searchForAvailabilityHotel request: %v", err)
		}

		searchReq.Header.Set("Authorization", "Bearer "+token)
		searchReq.Header.Set("Content-Type", "application/json")

		client := &http.Client{
			Timeout: 200 * time.Second,
		}
		searchResp, err := client.Do(searchReq)
		if err != nil {
			t.Fatalf("Error sending searchForAvailabilityHotel request: %v", err)
		}
		defer searchResp.Body.Close()

		assert.Equal(t, http.StatusOK, searchResp.StatusCode, "Unexpected status code for searchForAvailabilityHotel request")

		searchRespBody, err := io.ReadAll(searchResp.Body)
		if err != nil {
			t.Fatalf("Error reading searchForAvailabilityHotel response body: %v", err)
		}

		if len(searchRespBody) == 0 {
			t.Fatalf("searchForAvailabilityHotel response body is empty")
		}

		//t.Logf("searchForAvailabilityHotel response body: %s", string(searchRespBody))
	}
*/
