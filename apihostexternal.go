package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-errors/errors"
)

type BookingReportResponse struct {
	Items []*BookingReportItem `json:"items"`
}

type BookingReportItem struct {
	Status              string `json:"status"`
	BookingReference    string `json:"bookingReference"`
	CheckIn             string `json:"checkIn"`
	CheckOut            string `json:"checkOut"`
	FirstName           string `json:"firstName"`
	LastName            string `json:"lastName"`
	HotelName           string `json:"hotelName"`
	RoomTypeName        string `json:"roomTypeName"`
	BookingCreationDate string `json:"bookingCreationDate"`
}

func MockBookingRepostResponse() *BookingReportResponse {

	bookingReportResponse := &BookingReportResponse{Items: []*BookingReportItem{}}

	for i := 0; i < 10; i++ {

		bookingReportResponse.Items = append(bookingReportResponse.Items,
			&BookingReportItem{
				Status:              "confirmed",
				BookingReference:    fmt.Sprintf("mock reference #%d", i+1),
				CheckIn:             "2017-08-01",
				CheckOut:            "2017-08-03",
				FirstName:           "John",
				LastName:            "Doe",
				HotelName:           "Four Seasons Hotel Sydney",
				RoomTypeName:        "Double Superior ( Ocean View )",
				BookingCreationDate: "2017-07-01 18:23",
			})
	}

	return bookingReportResponse
}

type SearchResponse struct {
	ResponseStatus *ResponseStatus `json:"status"`
	Hotels         []*Hotel        `json:"hotels"`
}

type ResponseStatus struct {
	Code             int    `json:"code"`
	ErrorDescription string `json:"ErrorDescription"`
}

type Hotel struct {
	Name                  string   `json:"name"`
	Images                []string `json:"images"`
	StarRating            float32  `json:"starRating"`
	AllGuestsRequired     bool     `json:"allGuestsRequired"`
	NationalityRequired   bool     `json:"nationalityRequired"`
	SpecialRequestAllowed bool     `json:"specialRequestAllowed"`
	Rooms                 []*Room  `json:"rooms"`
}

type Room struct {
	Ref                string  `json:"ref"`
	Name               string  `json:"name"`
	Total              float32 `json:"total"`
	Surcharges         float32 `json:"surcharges"`
	LocalSurcharges    float32 `json:"localSurcharges"`
	IsRefundable       bool    `json:"isRefundable"`
	CancellationPolicy string  `json:"cancellationPolicy"`
}

func MockSearchResponse() *SearchResponse {

	searchResponse := &SearchResponse{Hotels: []*Hotel{}, ResponseStatus: &ResponseStatus{Code: 200, ErrorDescription: ""}}

	for i := 0; i < 10; i++ {

		hotel := &Hotel{
			Name: "Four Seasons Hotel Sydney",
			Images: []string{
				"https://s3-ap-southeast-2.amazonaws.com/content-room-res/125839a_hb_a_003_z.jpg",
				"https://s3-ap-southeast-2.amazonaws.com/content-room-res/125839a_hb_w_012_z.jpg",
			},
			StarRating:            4.5,
			AllGuestsRequired:     true,
			NationalityRequired:   true,
			SpecialRequestAllowed: true,
			Rooms: []*Room{},
		}

		for j := 0; j < 3; j++ {

			hotel.Rooms = append(hotel.Rooms, &Room{
				Ref:                fmt.Sprintf("mock reference %d-%d", i+1, j+1),
				Name:               fmt.Sprintf("Double Superior ( Ocean View ) Type %d", j+1),
				Total:              100.0 + 20.0*float32(j),
				Surcharges:         20.0,
				LocalSurcharges:    50.0,
				IsRefundable:       true,
				CancellationPolicy: "FREE Cancellation until 22/11/2017",
			})
		}

		searchResponse.Hotels = append(searchResponse.Hotels, hotel)
	}

	return searchResponse
}

type BookingResponse struct {
	ResponseStatus   *ResponseStatus `json:"status"`
	BookingReference string          `json:"bookingReference"`
}

func MockBookingResponse() *BookingResponse {

	bookingResponse := &BookingResponse{ResponseStatus: &ResponseStatus{Code: 200, ErrorDescription: ""}, BookingReference: "HUh3434ni343rd3efrGYG"}
	return bookingResponse
}

type BookingCancellationResponse struct {
	ResponseStatus               *ResponseStatus `json:"status"`
	CancellationRequestReference string          `json:"cancellationRequestReference"`
}

func MockBookingCancellationResponse() *BookingCancellationResponse {

	bookingCancellationResponse := &BookingCancellationResponse{ResponseStatus: &ResponseStatus{Code: 200, ErrorDescription: ""}, CancellationRequestReference: "HUh3434ni343rd3efrGYG"}
	return bookingCancellationResponse
}

func main() {

	if len(os.Args) == 0 {
		return
	}

	port := os.Args[1]

	fmt.Printf("Starting on %s\n", port)

	http.HandleFunc("/search", HandleSearch)
	http.HandleFunc("/report", HandleReport)
	http.HandleFunc("/book", HandleBook)
	http.HandleFunc("/cancel", HandleCancel)

	fmt.Printf("Started on %s\n", port)

	http.ListenAndServe(":"+port, nil)
}

func HandleCancel(w http.ResponseWriter, r *http.Request) {

	defer func() {
		if err := recover(); err != nil {

			log.Printf(fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()))

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}()

	bookingCancellationResponse := MockBookingCancellationResponse()

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(bookingCancellationResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleBook(w http.ResponseWriter, r *http.Request) {

	defer func() {
		if err := recover(); err != nil {

			log.Printf(fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()))

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}()

	bookingResponse := MockBookingResponse()

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(bookingResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleSearch(w http.ResponseWriter, r *http.Request) {

	defer func() {
		if err := recover(); err != nil {

			log.Printf(fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()))

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}()

	searchResponse := MockSearchResponse()

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(searchResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleReport(w http.ResponseWriter, r *http.Request) {

	defer func() {
		if err := recover(); err != nil {

			log.Printf(fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()))

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}()

	bookingRepostResponse := MockBookingRepostResponse()

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(bookingRepostResponse)

	w.Write(outputBuffer.Bytes())
}
