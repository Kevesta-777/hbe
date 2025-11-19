package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	//hbecommon "roomres/hbe/common"
	httperrors "roomres/errors"
	geo "roomres/geo"
	itinerary "roomres/itinerary"
	notification "roomres/notification"
	repository "roomres/repository"
	roomresutils "roomres/utils"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"
)

var (
	repositoryFactory *repository.RepositoryFactory
	HbeSignature      string
)

func main() {

	defer Close()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) == 0 {
		return
	}

	port := os.Args[1]

	Init()

	fmt.Printf("Starting on %s\n", port)

	http.HandleFunc("/itinerary/booking-search", HandleItineraryBookingSearch)
	http.HandleFunc("/itinerary/generate-new-code", HandleItineraryGenerateNewCode)
	http.HandleFunc("/notification/bookingevent", HandleNotificationBookingEvent)
	http.HandleFunc("/geo/resolve", HandleGeoResolution)

	fmt.Printf("Started on %s\n", port)

	http.ListenAndServe(":"+port, nil)
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	HbeSignature = os.Getenv("HBE_SIGNATURE")
}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func CheckSignature(w http.ResponseWriter, r *http.Request, method string, log roomresutils.ILog) bool {

	if r.Header.Get("Hbe-Signature") != HbeSignature {

		log.LogEvent(roomresutils.EventTypeInfo2,
			"StatusUnauthorized ",
			method,
		)

		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("401"))

		return false
	}

	return true
}

/*
func GetMaxAllowedLogInfo() roomresutils.EventType {

	var eventType roomresutils.EventType = roomresutils.EventTypeInfo1

	logInfoLevel, _ := strconv.Atoi(os.Getenv("LOG_INFO_LEVEL"))

	if logInfoLevel == 1 {
		eventType = roomresutils.EventTypeInfo1
	} else if logInfoLevel == 2 {
		eventType = roomresutils.EventTypeInfo2
	} else if logInfoLevel == 3 {
		eventType = roomresutils.EventTypeInfo3
	}

	return eventType
}

func CreateRootLogScope() roomresutils.ILog {
	return roomresutils.NewLog(
		roomresutils.LogSettings{
			AllowErrors:    true,
			AllowWarnings:  true,
			MaxAllowedInfo: GetMaxAllowedLogInfo(),
		},
		[]roomresutils.ILogProvider{roomresutils.NewConsoleLogProvider()}).StartLogScope(roomresutils.LogScopeRef{})
}
*/

func CreateRootLogScope() roomresutils.ILog {
	return roomresutils.CreateRootLogScopeUsingDefaults()
}

func HandleGeoResolution(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		resolutionRequest := request.(*geo.ResolutionRequest)

		resolutionApi := geo.NewGeoResolutionApi(
			logScope,
			repositoryFactory,
		)

		response = resolutionApi.Resolve(resolutionRequest)

		return response, nil
	}

	HandleRequest(w, r, &geo.ResolutionRequest{}, "HandleGeoResolution", action)
}

func HandleNotificationBookingEvent(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		bookingEvent := request.(*notification.BookingEvent)

		notificationApi := notification.NewBookingNotificationApi(
			logScope,
			repositoryFactory,
			[]notification.IBookingNotificationSubscriber{
				notification.NewTroovoBookingNotificationSubscriberWithDefaults(repositoryFactory, logScope),
			},
		)

		response = notificationApi.BroadcastBookingEvent(bookingEvent)

		return response, nil
	}

	HandleRequest(w, r, &notification.BookingEvent{}, "HandleNotificationBookingEvent", action)
}

func HandleItineraryBookingSearch(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		searchRequest := request.(*itinerary.BookingGroupSearchRequest)

		itineraryApi := itinerary.NewItineraryApi(
			repositoryFactory.CreateItineraryRepository(),
			repositoryFactory.CreateAgencyRepository(),
			repositoryFactory.CreateUserRepository(),
		)

		response = itineraryApi.BookingGroupSearch(searchRequest)

		return response, nil
	}

	HandleRequest(w, r, &itinerary.BookingGroupSearchRequest{}, "HandleItineraryBookingSearch", action)
}

func HandleItineraryGenerateNewCode(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		requestObj := request.(*itinerary.ItineraryCodeRequest)

		itineraryApi := itinerary.NewItineraryApi(
			repositoryFactory.CreateItineraryRepository(),
			repositoryFactory.CreateAgencyRepository(),
			repositoryFactory.CreateUserRepository(),
		)

		response = itineraryApi.GenerateNewItineraryCode(requestObj)

		return response, nil
	}

	HandleRequest(w, r, &itinerary.ItineraryCodeRequest{}, "HandleItineraryGenerateNewCode", action)
}

func HandleRequest(
	w http.ResponseWriter,
	r *http.Request,
	requestType interface{},
	actionName string,
	action func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError),
) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				actionName+" ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)

			return

		}
	}(logScope)

	if !CheckSignature(w, r, actionName, logScope) {
		return
	}

	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	bodyBuf := &bytes.Buffer{}
	bodyBuf.ReadFrom(r.Body)

	{
		s := bodyBuf.String()

		logScope.LogEvent(roomresutils.EventTypeInfo2,
			actionName+" request",
			fmt.Sprintf("%s - %s - requestdata: >>%s<<", r.RemoteAddr, r.Header.Get("X-Forwarded-For"), s),
		)
	}

	err := json.NewDecoder(bytes.NewReader(bodyBuf.Bytes())).Decode(requestType)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	response, httpErr := action(requestType, logScope)

	if httpErr != nil {
		http.Error(w, httpErr.String(), int(httpErr.Code))
	}

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(response)

	w.Write(outputBuffer.Bytes())
}
