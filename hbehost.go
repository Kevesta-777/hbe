package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"roomres/action/hotelprovidercontent"
	"roomres/action/provideractivitylog"
	"roomres/action/strategy"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	roomresutils "roomres/utils"
	"time"

	hbe "roomres/hbe"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"
)

var HbeSignature string
var repositoryFactory *repository.RepositoryFactory
var repositoryFactoryLog *repository.RepositoryFactory
var profiles []*repository.Profile
var strategyAction *strategy.StrategyAction
var hotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction

var providerActivityLogTaskQueueManager *utils.TaskManager

func main() {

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

	http.HandleFunc("/search", HandleSearchRequest)
	http.HandleFunc("/makebooking", HandleMakeBookingRequest)
	http.HandleFunc("/requestbookingcancellation", HandleCancelBookingRequest)
	http.HandleFunc("/confirmbookingcancellation", HandleCancelBookingConfirmRequest)
	http.HandleFunc("/sendspecialrequest", HandleSendSpecialRequest)
	http.HandleFunc("/getroomcxl", HandleGetRoomCxl)
	http.HandleFunc("/getbookinginfo", HandleGetBookingInfo)
	http.HandleFunc("/findbookinginfo", HandleFindBookingInfo)
	http.HandleFunc("/listbookingreport", HandleListBookingReportRequest)

	fmt.Printf("Started on %s\n", port)

	http.ListenAndServe(":"+port, nil)
}

func Init() {
	HbeSignature = os.Getenv("HBE_SIGNATURE")

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	repositoryFactoryLog = repository.NewRepositoryFactoryByName("LOG")

	profileRepository := repositoryFactory.CreateProfileRepository()
	profiles = profileRepository.List(true)

	profilesMap := profileRepository.Map(true)

	strategyAction = strategy.NewStrategyAction(&rrcontext.Context{
		User:                 nil,
		Agency:               nil,
		Profiles:             profilesMap,
		RepositoryFactory:    repositoryFactory,
		RepositoryFactoryLog: repositoryFactoryLog,
		Log:                  roomresutils.CreateRootLogScope(),
	})

	hotelProviderContentAction = hotelprovidercontent.NewHotelProviderContentAction(&rrcontext.Context{
		User:                 nil,
		Agency:               nil,
		Profiles:             profilesMap,
		RepositoryFactory:    repositoryFactory,
		RepositoryFactoryLog: repositoryFactoryLog,
		Log:                  roomresutils.CreateRootLogScope(),
	})

	providerActivityLogTaskQueueManager = utils.CreateTaskManager(
		&utils.TaskManagerSettings{
			MaxConcurrentProcessors: 1,
			MaxTaskBufferSize:       100000,
		},
		&provideractivitylog.ProviderActivityLogTaskPricessorFactory{
			&rrcontext.Context{
				User:                 nil,
				Agency:               nil,
				RepositoryFactory:    repositoryFactory,
				RepositoryFactoryLog: repositoryFactoryLog,
				Log:                  utils.CreateRootLogScope(),
			},
		},
	)

	providerActivityLogTaskQueueManager.StartProcessing()
}

func Close() {
	if repositoryFactory != nil {
		repositoryFactory.Close()
	}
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

func HandleMakeBookingRequest(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			//logScope.LogEvent(roomresutils.EventTypeError, "HandleMakeBookingRequest", fmt.Sprintf("%v", err))

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleMakeBookingRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "makebooking", logScope) {
		return
	}
	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"makebooking request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)
	if r.URL.Path != "/makebooking" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"makebooking not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}
	var hotelBookingRequest models.BookingRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}
	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&hotelBookingRequest)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	hotelBookingResponse := hotelBookingEngine.MakeBooking(&hotelBookingRequest)
	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(hotelBookingResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleSearchRequest(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleSearchRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)

			return

		}
	}(logScope)

	if !CheckSignature(w, r, "search", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"search request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/search" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"search not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var hotelSearchRequest models.HotelSearchRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 500000)

	err := json.NewDecoder(r.Body).Decode(&hotelSearchRequest)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"search request",
		fmt.Sprintf("%d-%d", hotelSearchRequest.ProviderId, len(hotelSearchRequest.HotelIds)),
	)

	time1 := time.Now()

	//fmt.Println("hotelSearchRequest.HotelIds", hotelSearchRequest.HotelIds[0])

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	hotelSearchResponse := hotelBookingEngine.SearchRequest(&hotelSearchRequest)

	outputBuffer := new(bytes.Buffer)
	fmt.Println("hotelSearchResponse", len(hotelSearchResponse.Hotels))
	// fmt.Println("CancellationPolicy", hotelSearchResponse.Hotels[0].RoomTypes[0].CancellationPolicy)
	json.NewEncoder(outputBuffer).Encode(hotelSearchResponse)

	time2 := time.Now()

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"search response",
		fmt.Sprintf("%d-%d-%.3f", hotelSearchRequest.ProviderId, len(hotelSearchResponse.Hotels), time2.Sub(time1).Seconds()),
	)

	//release memory sooner rather than later
	hotelSearchRequest = models.HotelSearchRequest{}

	w.Write(outputBuffer.Bytes())
}

func HandleCancelBookingRequest(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			//logScope.LogEvent(roomresutils.EventTypeError, "HandleCancelBookingRequest", fmt.Sprintf("%v", err))

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleCancelBookingRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "requestbookingcancellation", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"requestbookingcancellation request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/requestbookingcancellation" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"requestbookingcancellation not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var bookingCancelRequest models.BookingCancelRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&bookingCancelRequest)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	cancelBookingResponse := hotelBookingEngine.CancelBooking(&bookingCancelRequest)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(cancelBookingResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleCancelBookingConfirmRequest(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			//logScope.LogEvent(roomresutils.EventTypeError, "HandleCancelBookingConfirmRequest", fmt.Sprintf("%v", err))

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleCancelBookingConfirmRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "confirmbookingcancellation", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"confirmbookingcancellation request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/confirmbookingcancellation" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"confirmbookingcancellation not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var bookingCancelConfirmationRequest models.BookingCancelConfirmationRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&bookingCancelConfirmationRequest)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	cancelBookingConfirmationResponse := hotelBookingEngine.CancelBookingConfirm(&bookingCancelConfirmationRequest)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(cancelBookingConfirmationResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleSendSpecialRequest(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			//logScope.LogEvent(roomresutils.EventTypeError, "HandleSendSpecialRequest", fmt.Sprintf("%v", err))

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleSendSpecialRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "sendspecialrequest", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"sendspecialrequest request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/sendspecialrequest" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"sendspecialrequest not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var bookingSpecialRequestRequest models.BookingSpecialRequestRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&bookingSpecialRequestRequest)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	bookingSpecialRequestResponse := hotelBookingEngine.SendSpecialRequest(&bookingSpecialRequestRequest)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(bookingSpecialRequestResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleGetRoomCxl(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleGetRoomCxl ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "getroomcxl", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"getroomcxl request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/getroomcxl" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"getroomcxl not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var roomCxlRequest models.RoomCxlRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&roomCxlRequest)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	roomCxlResponse := hotelBookingEngine.GetRoomCxl(&roomCxlRequest)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(roomCxlResponse)

	w.Write(outputBuffer.Bytes())
}

func HandleGetBookingInfo(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleGetBookingInfo ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "getbookinginfo", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"getbookinginfo request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/getbookinginfo" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"getbookinginfo not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var request models.BookingInfoRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	response := hotelBookingEngine.GetBookingInfo(&request)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(response)

	w.Write(outputBuffer.Bytes())
}

func HandleFindBookingInfo(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleFindBookingInfo ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "findbookinginfo", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"findbookinginfo request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	if r.URL.Path != "/findbookinginfo" {
		logScope.LogEvent(roomresutils.EventTypeInfo2,
			"findbookinginfo not found ",
			fmt.Sprintf("%s", r.URL.Path),
		)
	}

	var request models.FindBookingInfoRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	response := hotelBookingEngine.FindBookingInfo(&request)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(response)

	w.Write(outputBuffer.Bytes())
}

func HandleListBookingReportRequest(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleListBookingReportRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)
			return
		}
	}(logScope)

	if !CheckSignature(w, r, "bookingreport request", logScope) {
		return
	}

	logScope.LogEvent(roomresutils.EventTypeInfo2,
		"bookingreport request",
		fmt.Sprintf("%s - %s", r.RemoteAddr, r.Header.Get("X-Forwarded-For")),
	)

	var request models.BookingReportRequest
	if r.Body == nil {
		http.Error(w, "Please send a request body", 400)
		return
	}

	//r.Body = http.MaxBytesReader(w, r.Body, 100000)

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	hotelBookingEngine := hbe.NewHotelBookingEngine(logScope, repositoryFactory, profiles, strategyAction, hotelProviderContentAction, providerActivityLogTaskQueueManager)
	response := hotelBookingEngine.ListBookingReport(&request)

	outputBuffer := new(bytes.Buffer)

	json.NewEncoder(outputBuffer).Encode(response)

	w.Write(outputBuffer.Bytes())
}
