package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"roomres/action"
	"roomres/action/auth"
	"roomres/controller"
	httperrors "roomres/errors"
	"roomres/model"
	repository "roomres/repository"
	"roomres/rrcontext"
	roomresutils "roomres/utils"
	"strconv"
	"time"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

var (
	repositoryFactory *repository.RepositoryFactory
	authAction        *auth.AuthAction

	tickers       []*time.Ticker
	tickerActions []func()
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

	mux := http.NewServeMux()

	//http://ec2-13-211-188-194.ap-southeast-2.compute.amazonaws.com:3004/v2/itinerary/booking/get
	//http.HandleFunc("/v2/itinerary/register", HandleItineraryItemRegister)
	mux.HandleFunc("/v2/itinerary/save", HandleItinerarySave)
	mux.HandleFunc("/v2/itinerary/create", HandleItineraryCreate)
	mux.HandleFunc("/v2/itinerary/add", HandleItineraryAdd)
	mux.HandleFunc("/v2/itinerary/refresh", HandleItineraryRefresh)
	mux.HandleFunc("/v2/itinerary/get", HandleItineraryGet)
	//mux.HandleFunc("/v2/itinerary/list", HandleItineraryList)
	mux.HandleFunc("/v2/itinerary/booking/delete", HandleItineraryBookingDelete)
	mux.HandleFunc("/v2/itinerary/booking/cancel", HandleItineraryBookingCancel)
	mux.HandleFunc("/v2/itinerary/confirm", HandleItineraryConfirm)
	mux.HandleFunc("/v2/itinerary/search", HandleSearchItineraries)
	mux.HandleFunc("/v2/itinerary/change", HandleChangeItinerary)
	mux.HandleFunc("/v2/itinerary/delete", HandleDeleteItinerary)
	mux.HandleFunc("/v2/booking/bookingreport", HandleGenerateBookingReport)
	mux.HandleFunc("/v2/booking/change", HandleChangeBooking)

	//ChangeBooking

	//

	mux.HandleFunc("/v2/ip/country", HandleCountryResoluton)

	mux.HandleFunc("/v2/test", HandleTest)

	c := cors.New(cors.Options{
		AllowCredentials: true,
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		// Enable Debugging for testing, consider disabling in production
		Debug: true,
	})

	handler := c.Handler(mux)

	fmt.Printf("Started on %s\n", port)

	http.ListenAndServe(":"+port, handler)
}

func Init() {

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	authAction = auth.NewAuthAction(&rrcontext.Context{

		User:   nil,
		Agency: nil,

		Request: nil,

		RepositoryFactory: repositoryFactory,
		Log:               nil,
	})

	tickerMinutes, err := strconv.Atoi(os.Getenv("TICKER_MINUTES"))

	if err != nil {
		tickerMinutes = 60
	}

	tickers = append(tickers, time.NewTicker(time.Duration(tickerMinutes)*time.Minute))
	tickerActions = append(tickerActions, func() {

		itineraryTickerAction := action.NewItineraryTickerAction(&rrcontext.Context{

			User:   nil,
			Agency: nil,

			Request: nil,

			RepositoryFactory: repositoryFactory,
			Log:               nil,
		})

		itineraryTickerAction.ProcessItineraries()
	})

	for i, ticker := range tickers {

		go func() {

			for t := range ticker.C {

				fmt.Println("Tick at", t)

				tickerActions[i]()

				if err := recover(); err != nil {

					fmt.Printf("Ticker Error %s", fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()))
				}
			}
		}()
	}

}

func Close() {

	if repositoryFactory != nil {
		fmt.Printf("Finalized\n")
		repositoryFactory.Close()
	}
}

func GetContext(r *http.Request, logScope roomresutils.ILog) *rrcontext.Context {

	context := &rrcontext.Context{

		User:    nil,
		Agency:  nil,
		Profile: nil,

		Request: r,

		RepositoryFactory: repositoryFactory,
		Log:               logScope,
	}

	context.Agency = authAction.GetAgency(1)
	context.Profile = authAction.GetProfile(context.Agency.ProfileId)

	profiles := repositoryFactory.CreateProfileRepository().List(true)

	context.Profiles = map[int]*repository.Profile{}
	for _, profile := range profiles {
		context.Profiles[profile.Id] = profile
	}

	return context
}

func HandleTest(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		webapiController := controller.NewTestController(rContext)

		i := webapiController.TestEmail()

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", nil, "HandleTest", action)
}

//HandleChangeBooking

func HandleChangeBooking(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		bookingChangeRequest := request.(*model.BookingChangeRequest)

		webapiController := controller.NewBookingController(rContext)

		i := webapiController.ChangeBooking(bookingChangeRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &model.BookingChangeRequest{}, "HandleChangeBooking", action)
}

func HandleGenerateBookingReport(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		bookingReportRequest := request.(*model.BookingReportRequest)

		webapiController := controller.NewBookingController(rContext)

		i := webapiController.GenerateBookingReport(bookingReportRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &model.BookingReportRequest{}, "HandleGenerateBookingReport", action)
}

func HandleDeleteItinerary(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryChangeRequest := request.(*model.ItineraryDeleteRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.DeleteItinerary(itineraryChangeRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &model.ItineraryDeleteRequest{}, "HandleDeleteItinerary", action)
}

func HandleChangeItinerary(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryChangeRequest := request.(*model.ItineraryChangeRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.ChangeItinerary(itineraryChangeRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &model.ItineraryChangeRequest{}, "HandleChangeItinerary", action)
}

func HandleSearchItineraries(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itinerarySearchRequest := request.(*model.ItinerarySearchRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.SearchItineraries(itinerarySearchRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &model.ItinerarySearchRequest{}, "HandleSearchItineraries", action)
}

func HandleItineraryConfirm(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryRequest := request.(*repository.ItineraryRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.ConfirmItinerary(itineraryRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryRequest{}, "HandleItineraryConfirm", action)
}

func HandleItineraryBookingDelete(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryBookingRequest := request.(*repository.ItineraryBookingRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.DeleteItineraryBooking(itineraryBookingRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryBookingRequest{}, "HandleItineraryBookingDelete", action)
}

func HandleItineraryBookingCancel(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryBookingRequest := request.(*repository.ItineraryBookingRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.CancelItineraryBooking(itineraryBookingRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryBookingRequest{}, "HandleItineraryBookingCancel", action)
}

func HandleCountryResoluton(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		webapiController := controller.NewIpResolutionController(rContext)

		i := webapiController.ResolveCountryByCloudFrontHeader()

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", nil, "IpResolutionRequest", action)
}

/*
func HandleItineraryList(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryFilterRequest := request.(*repository.ItineraryFilterRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.ListItineraries(itineraryFilterRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryFilterRequest{}, "ItineraryFilterRequest", action)
}*/

func HandleItineraryGet(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryRefreshRequest := request.(*repository.ItineraryRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.GetItinerary(itineraryRefreshRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryRequest{}, "ItineraryRequest", action)
}

func HandleItineraryRefresh(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryRefreshRequest := request.(*repository.ItineraryRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.RefreshItinerary(itineraryRefreshRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryRequest{}, "ItineraryRequest", action)
}

func HandleItineraryAdd(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryRequest := request.(*repository.ItineraryCreationRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.AddBookingToItinerary(itineraryRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryCreationRequest{}, "AddBookingToItinerary", action)
}

func HandleItineraryCreate(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itineraryRequest := request.(*repository.ItineraryCreationRequest)

		webapiController := controller.NewItineraryController(rContext)

		i := webapiController.CreateItinerary(itineraryRequest)

		if i.Error != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, i.Marshal())
		}

		return i.Body, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.ItineraryCreationRequest{}, "ItineraryCreationRequest", action)
}

func HandleItinerarySave(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		rContext := GetContext(r, logScope)

		itinerary := request.(*repository.Itinerary)

		webapiController := controller.NewItineraryController(rContext)

		i, e := webapiController.SaveItinerary(itinerary)

		if e != nil {
			return nil, httperrors.New(httperrors.HttpApplicationError, e.Error())
		}

		return i, nil
	}

	roomresutils.HandleRequest(w, r, "", &repository.Itinerary{}, "Itinerary", action)
}

/*
func HandleItineraryItemRegister(w http.ResponseWriter, r *http.Request) {

	action := func(request interface{}, logScope roomresutils.ILog) (response interface{}, err *httperrors.HttpError) {

		itineraryItem := request.(*booking.ItineraryItem)

		//itineraryItem =

		return itineraryItem, nil
	}

	roomresutils.HandleRequest(w, r, "", &booking.ItineraryItem{}, "ItineraryItem", action)
}
*/
