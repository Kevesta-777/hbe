package action

import (
	"encoding/json"
	"fmt"
	"net/url"
	"roomres/action/attraction"
	"roomres/action/carrental"
	"roomres/action/deferred"
	"roomres/action/email"
	"roomres/action/loyalty"
	"roomres/action/multitour"
	"roomres/hbemodels"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sort"
	"strconv"
	"time"

	. "github.com/ahmetb/go-linq"
)

const (
	MaxBookingsInReport int = 100

	BookingReportStatusPendingEnum         int = 3
	BookingReportStatusConfirmedEnum       int = 5
	BookingReportStatusCancelledEnum       int = 10
	BookingReportStatusDeferredPaymentEnum int = 109
	BookingReportRequestedCancellationEnum int = 12
	BookingReportCancelledWithChargesEnum  int = 14

	BookingReportStatusPendingText               string = "Pending"
	BookingReportStatusConfirmedText             string = "Confirmed"
	BookingReportStatusCancelledText             string = "Cancelled"
	BookingReportStatusDeferredPaymentText       string = "Pending Payment"
	BookingReportStatusRequestedCancellationText string = "Requested Cancellation"
	BookingReportCancelledWithChargesText        string = "Cancelled with Charges"
)

type BookingAction struct {
	Context     *rrcontext.Context
	HbeClient   *hbemodels.HbeClient
	EmailClient *utils.EmailClient

	BookingRepository             repository.IBookingRepository
	BookingAgentRequestRepository repository.IBookingAgentRequestRepository
	BookingItineraryRepository    repository.IBookingItineraryRepository
	HotelRepository               repository.IHotelRepository
	AgencyRepository              repository.IAgencyRepository
	UserRepository                repository.IUserRepository
	TransferBookingRepository     repository.ITransferBookingRepository
	ProviderRepository            repository.IProviderRepository
	RefundRepository              repository.IRefundRepository

	LoyaltyAction    *loyalty.LoyaltyAction
	AttractionAction *attraction.AttractionAction
	CarRentalAction  *carrental.CarRentalAction
	MultiTourAction  *multitour.MultiTourAction
	EmailAction      *email.EmailAction
}

func NewBookingAction(context *rrcontext.Context) *BookingAction {
	return &BookingAction{
		Context:     context,
		HbeClient:   hbemodels.NewHbeClientWithDefaults(context),
		EmailClient: utils.NewEmailClient(),

		BookingRepository:             context.RepositoryFactory.CreateBookingRepository(),
		HotelRepository:               context.RepositoryFactory.CreateHotelRepository(),
		AgencyRepository:              context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                context.RepositoryFactory.CreateUserRepository(),
		TransferBookingRepository:     context.RepositoryFactory.CreateTransferBookingRepository(),
		BookingItineraryRepository:    context.RepositoryFactory.CreateBookingItineraryRepository(),
		BookingAgentRequestRepository: context.RepositoryFactory.CreateBookingAgentRequestRepository(),
		ProviderRepository:            context.RepositoryFactory.CreateProviderRepository(),
		RefundRepository:              context.RepositoryFactory.CreateRefundRepository(),

		AttractionAction: attraction.NewAttractionAction(context),
		CarRentalAction:  carrental.NewCarRentalAction(context),
		MultiTourAction:  multitour.NewMultiTourAction(context),
		LoyaltyAction:    loyalty.NewLoyaltyAction(context),
		EmailAction:      email.NewEmailAction(context),
	}
}

func (m *BookingAction) GenerateBookingReport(request *model.BookingReportRequest) *model.BookingReportResponse {

	return m.GenerateBookingReportLimit(request, MaxBookingsInReport)
}

func (m *BookingAction) GenerateBookingReportLimit(request *model.BookingReportRequest, limit int) *model.BookingReportResponse {

	request.DateTo, _ = url.QueryUnescape(request.DateTo)
	request.DateFrom, _ = url.QueryUnescape(request.DateFrom)

	if request.FilterBy == "createDate" {

		getDate := func(value string, inc int) (string, error) {
			date, err := time.Parse(utils.LayoutDDMMYYYY_Backslash, value)
			return date.AddDate(0, 0, inc).UTC().Format(utils.LayoutYYYYMMDDHHMMSS), err
		}

		if value, err := getDate(request.DateFrom, 0); err == nil {
			request.DateFrom = value
		}

		if value, err := getDate(request.DateTo, 1); err == nil {
			request.DateTo = value
		}
	} else {

		getDate := func(value string, inc int) (string, error) {
			date, err := time.Parse(utils.LayoutDDMMYYYY_Backslash, value)
			return date.AddDate(0, 0, inc).Format(utils.LayoutYYYYMMDDHHMMSS), err
		}

		if value, err := getDate(request.DateFrom, 0); err == nil {
			request.DateFrom = value
		}

		if value, err := getDate(request.DateTo, 0); err == nil {
			request.DateTo = value
		}
	}

	if request.RateTypeId == "1" {
		request.RateTypeId = "ota"
	} else if request.RateTypeId == "2" {
		request.RateTypeId = "net"
	}

	allStatues := []int{
		repository.BookingHistoricFailedPending,
		repository.BookingStatusConfirmed,
		repository.BookingStatusCancelled,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusAgentRequestCancellation,
		repository.BookingStatusDepositTaken,
		repository.BookingStatusCancelledWithCharges,
	}

	statuses := allStatues

	if request.SearchText != "" {
		request.RateTypeId = ""
		request.FilterBy = ""

		if request.Status != "" {
			statusInt, err := strconv.Atoi(request.Status)
			if err == nil && utils.SetFuncIn(statusInt, []interface{}{3, repository.BookingStatusConfirmed, repository.BookingStatusCancelled, repository.BookingStatusItineraryDeferred, repository.BookingStatusAgentRequestCancellation, repository.BookingStatusDepositTaken}) {
				statuses = []int{statusInt}
			}
		}

	} else {

		if request.Status != "" {
			statusInt, err := strconv.Atoi(request.Status)
			if err == nil && utils.SetFuncIn(statusInt, []interface{}{3, repository.BookingStatusConfirmed, repository.BookingStatusCancelled, repository.BookingStatusItineraryDeferred, repository.BookingStatusAgentRequestCancellation, repository.BookingStatusDepositTaken}) {
				statuses = []int{statusInt}
			}
		}
	}

	if statuses[0] == repository.BookingStatusConfirmed {

		if request.PayStatus != "" {

			if request.Status != "" {
				statusInt, err := strconv.Atoi(request.PayStatus)
				if err == nil && utils.SetFuncIn(statusInt, []interface{}{3, repository.BookingStatusConfirmed, repository.BookingStatusCancelled, repository.BookingStatusItineraryDeferred, repository.BookingStatusAgentRequestCancellation, repository.BookingStatusDepositTaken}) {
					statuses = []int{statusInt}
				}
			}

		} else {

			statuses = append(statuses, repository.BookingStatusItineraryDeferred, repository.BookingStatusCancelledWithCharges)

		}

	} else if statuses[0] == repository.BookingStatusCancelled {

		statuses = append(statuses, repository.BookingStatusCancelledWithCharges)

	} else if statuses[0] == repository.BookingStatusPending {

		statuses = append(statuses, repository.BookingStatusItineraryDeferred, repository.BookingStatusDepositTaken)
	}

	userId := m.Context.User.Id

	//fmt.Printf("%v \n", m.Context.Agency.AgencySettingsParams)

	if m.Context.User.IsAdmin() ||
		(m.Context.Agency.AgencySettingsParams != nil && m.Context.Agency.AgencySettingsParams.AgentsSeeAllBookings) {
		userId = 0
	}

	bookings := m.BookingRepository.ListBookingsReport(
		request.AgencyId,
		userId,
		request.SearchText,
		"",
		statuses,
		request.RateTypeId,
		request.FilterBy,
		request.DateFrom,
		request.DateTo)

	if len(bookings) == 0 {

		bookings = m.BookingRepository.ListBookingsReport(
			request.AgencyId,
			userId,
			"",
			request.SearchText,
			statuses,
			request.RateTypeId,
			request.FilterBy,
			request.DateFrom,
			request.DateTo)
	}

	From(bookings).OrderByDescending(func(arg1 interface{}) interface{} {
		return arg1.(*repository.BookingReportShort).Id
	}).ToSlice(&bookings)

	if len(bookings) > limit {
		bookings = bookings[:limit]
	}

	itineraryCodes := map[string]string{}

	for _, booking := range bookings {

		if booking.BookingGroupCode != "" {
			if _, ok := itineraryCodes[booking.BookingGroupCode]; !ok {
				itineraryCodes[booking.BookingGroupCode] = booking.BookingGroupCode
			}
		}
	}

	bookingsWithItineraryCodes := m.BookingRepository.ListBookingsByItineraryCodes(
		request.AgencyId,
		func() []string {

			codes := []string{}

			for _, code := range itineraryCodes {
				codes = append(codes, code)
			}
			return codes
		}(),
		allStatues,
	)

	keyGen := func(id int, code string) string {
		return fmt.Sprintf("%d-%s", id, code)
	}

	bookingsWithItineraryCodesGroup := map[string]*repository.BookingReportShort{}

	for _, booking := range bookingsWithItineraryCodes {

		bookingsWithItineraryCodesGroup[keyGen(booking.Id, booking.BookingGroupCode)] = booking
	}

	for _, booking := range bookings {
		delete(bookingsWithItineraryCodesGroup, keyGen(booking.Id, booking.BookingGroupCode))
	}

	bookingsWithItineraryCodes = []*repository.BookingReportShort{}
	for _, booking := range bookingsWithItineraryCodesGroup {
		bookingsWithItineraryCodes = append(bookingsWithItineraryCodes, booking)
	}

	/*
		bookingsWithItineraryCodesGroupList := map[string][]*repository.BookingReportShort{}

		for _, booking := range bookingsWithItineraryCodesGroup {

			if _, ok := bookingsWithItineraryCodesGroupList[booking.BookingGroupCode]; !ok {

				bookingsWithItineraryCodesGroupList[booking.BookingGroupCode] = []*repository.BookingReportShort{}
			}

			bookingsWithItineraryCodesGroupList[booking.BookingGroupCode] = append(bookingsWithItineraryCodesGroupList[booking.BookingGroupCode], booking)
		}
	*/

	From(bookings).OrderByDescending(func(arg1 interface{}) interface{} {
		return arg1.(*repository.BookingReportShort).Id
	}).ToSlice(&bookings)

	bookings = append(bookings, bookingsWithItineraryCodes...)

	firstGroups := map[string]*repository.BookingReportShort{}
	allBookings := []*repository.BookingReportShort{}
	allBookingIds := []int{}

	for _, booking := range bookings {

		if booking.BookingGroupCode == "" {
			booking.SortingField1 = booking.Id
			booking.SortingField2 = 0
		} else {

			if firstBooking, ok := firstGroups[booking.BookingGroupCode]; ok {

				booking.SortingField1 = firstBooking.Id
				booking.SortingField2 = booking.Id //firstBooking.SortingField2 + 1
			} else {

				booking.SortingField1 = booking.Id
				booking.SortingField2 = booking.Id

				firstGroups[booking.BookingGroupCode] = booking
			}
		}

		allBookings = append(allBookings, booking)
		allBookingIds = append(allBookingIds, booking.Id)
	}

	/*
		From(allBookings).Sort(func(i interface{}, j interface{}) bool {

			booking1 := i.(*repository.BookingReportShort)
			booking2 := j.(*repository.BookingReportShort)

			return booking1.SortingField1 > booking2.SortingField1 ||
				(booking1.SortingField1 == booking2.SortingField1 && booking1.SortingField2 > booking2.SortingField2)

		}).ToSlice(&allBookings)

	*/

	fullBookings := m.BookingRepository.ListBookingsByIds(allBookingIds)
	fullBookingsMap := map[int]*repository.BookingReport{}
	for _, booking := range fullBookings {
		fullBookingsMap[booking.Id] = booking
	}

	fullBookingsReport := map[int]*model.BookingReportItem{}

	for _, booking := range allBookings {

		if fullBooking, ok := fullBookingsMap[booking.Id]; ok {

			var err error

			fullBooking.BookingDetails, err = m.BookingRepository.DecodeJson(fullBooking.DetailsJson)

			if err != nil {
				//fmt.Printf("Error getting booking details %d %s %v \n", fullBooking.Id, err.Error(), *fullBooking.BookingDetails)
			}

			//response.Items = append(response.Items, m.PopulateBookingReport(fullBooking))
			fullBookingsReport[booking.Id] = m.PopulateBookingReport(fullBooking)
		}
	}

	response := &model.BookingReportResponse{Items: []*model.BookingReportItem{}}

	requestStatus := -1

	if request.Status != "" {
		statusInt, err := strconv.Atoi(request.Status)
		if err == nil {
			requestStatus = statusInt
		}
	}

	if request.PayStatus == "109" || requestStatus == repository.BookingStatusItineraryDeferred {

		sort.Slice(allBookings, func(i, j int) bool {

			booking1 := allBookings[i]
			booking2 := allBookings[j]

			var booking1Full, booking2Full *model.BookingReportItem

			booking1Full = fullBookingsReport[booking1.Id]
			booking2Full = fullBookingsReport[booking2.Id]

			if booking1Full == nil || booking2Full == nil {
				return false
			}

			if booking1Full.PaymentDate == "" {
				return false
			}

			if booking2Full.PaymentDate == "" {
				return true
			}

			return booking1Full.PaymentDateTime.Before(booking2Full.PaymentDateTime)
		})

	} else {

		sort.Slice(allBookings, func(i, j int) bool {

			booking1 := allBookings[i]
			booking2 := allBookings[j]

			return booking1.SortingField1 > booking2.SortingField1 ||
				(booking1.SortingField1 == booking2.SortingField1 && booking1.SortingField2 > booking2.SortingField2)

		})
	}

	for _, bookingReportShort := range allBookings {

		if fullBookingReport, ok := fullBookingsReport[bookingReportShort.Id]; ok {

			response.Items = append(response.Items, fullBookingReport)
		}
	}

	return response
}

func (m *BookingAction) PopulateBookingReport(bookingReport *repository.BookingReport) *model.BookingReportItem {

	currentDate := time.Now().UTC()
	currentSydneyDate := utils.GetLocalCompanyTime(currentDate)

	var (
		activityDetails  *model.AttractionDetails
		carrentalDetails *model.CarRentalDetails
		multitourDetails *model.MultiTourDetails
		err              error
	)

	if bookingReport.ProductTypeId == repository.ProductTypeIdAttraction && bookingReport.ActivityInfo != "" {
		activityDetails, err = model.NewAttractionDetailsFromJson(bookingReport.ActivityInfo)

		if err != nil {
			activityDetails = nil
		}
	}

	if bookingReport.ProductTypeId == repository.ProductTypeIdCarRental {
		carrentalDetails, err = model.NewCarRentalDetailsFromJson(bookingReport.ActivityInfo)

		if err != nil {
			carrentalDetails = nil
		}
	}

	if bookingReport.ProductTypeId == repository.ProductTypeIdMultiTour {
		multitourDetails, err = model.NewMultiTourDetailsFromJson(bookingReport.ActivityInfo)

		if err != nil {
			multitourDetails = nil
		}
	}

	item := &model.BookingReportItem{

		StatusDisplay: func() string {

			switch bookingReport.Status {
			case BookingReportStatusPendingEnum:
				return BookingReportStatusPendingText
			case BookingReportStatusCancelledEnum:
				return BookingReportStatusCancelledText
			case BookingReportStatusConfirmedEnum, BookingReportStatusDeferredPaymentEnum:
				return BookingReportStatusConfirmedText
			case BookingReportRequestedCancellationEnum:
				return BookingReportStatusRequestedCancellationText
			case BookingReportCancelledWithChargesEnum:
				return BookingReportCancelledWithChargesText
			}

			return ""
		}(),

		Status:          bookingReport.Status,
		ItineraryStatus: bookingReport.ItineraryStatus,

		Id:               bookingReport.Id,
		ItineraryId:      bookingReport.ItineraryId,
		BookingGroupCode: bookingReport.BookingGroupCode,
		BookingRef:       bookingReport.BookingRef,
		ProductTypeId:    bookingReport.ProductTypeId,

		CheckIn:          bookingReport.CheckIn.Format(utils.LayoutDD_Month_YYYY),
		CheckInTime:      bookingReport.CheckIn,
		Total:            bookingReport.Total,
		CommissionPayout: bookingReport.CommissionPayout,

		PaymentDate: func() string {

			if bookingReport.Status == repository.BookingStatusItineraryDeferred {

				if bookingReport.PayByDate.Valid {

					return bookingReport.PayByDate.Time.Format(utils.LayoutDD_Month_YYYY)
				}

				if bookingReport.CancellationDeadline.Valid {

					//return bookingReport.CancellationDeadline.Time.AddDate(0, 0, -4).Format(utils.LayoutDD_Month_YYYY)

					paymentDate := deferred.DeferPaymentDateValue(bookingReport.CancellationDeadline, m.Context.Agency.DeferDays)

					if paymentDate.Valid {
						return paymentDate.Time.Format(utils.LayoutDD_Month_YYYY)
					}

					if currentSydneyDate.Before(bookingReport.CancellationDeadline.Time) {
						return currentSydneyDate.Format(utils.LayoutDD_Month_YYYY)
					}
				}

				return ""
			}

			if bookingReport.PaidAt.Valid {
				return bookingReport.PaidAt.Time.Format(utils.LayoutDD_Month_YYYY_HH_MM)
			}

			return ""
		}(),

		PaymentDateTime: func() time.Time {

			if bookingReport.Status == repository.BookingStatusItineraryDeferred {

				if bookingReport.PayByDate.Valid {

					return bookingReport.PayByDate.Time
				}

				if bookingReport.CancellationDeadline.Valid {

					//return bookingReport.CancellationDeadline.Time.AddDate(0, 0, -4).Format(utils.LayoutDD_Month_YYYY)

					paymentDate := deferred.DeferPaymentDateValue(bookingReport.CancellationDeadline, m.Context.Agency.DeferDays)

					if paymentDate.Valid {
						return paymentDate.Time
					}

					if currentSydneyDate.Before(bookingReport.CancellationDeadline.Time) {
						return currentSydneyDate
					}
				}

				return time.Now()
			}

			if bookingReport.PaidAt.Valid {
				return bookingReport.PaidAt.Time
			}

			return time.Now()
		}(),

		ProfileId:              bookingReport.ProfileId,
		RequestedPaymentMethod: bookingReport.RequestedPaymentMethod,

		PayByDate: func() string {

			if bookingReport.PayByDate.Valid {
				return bookingReport.PayByDate.Time.Format(utils.LayoutDD_Month_YYYY)
			}

			return ""
		}(),

		PaymentPending: func() bool {

			if bookingReport.Status == repository.BookingStatusItineraryDeferred {
				return true
			}

			return false
		}(),

		CreatedAt:     bookingReport.CreatedAt.Format(utils.LayoutDD_Month_YYYY_HH_MM),
		CreatedAtTime: bookingReport.CreatedAt,

		ProviderId: bookingReport.ProviderId,
		Nights:     utils.GetLos(bookingReport.CheckIn, bookingReport.CheckOut),

		SpecialRequest: bookingReport.SpecialRequest,

		//CancelPolicies: bookingReport.BookingDetails.CancelPolicies,

		CancelPolicies: func() string {

			if bookingReport.ProductTypeId == repository.ProductTypeIdAttraction {

				if activityDetails == nil {
					return ""
				}

				return activityDetails.CancellationPolicyText
			}

			if bookingReport.ProductTypeId == repository.ProductTypeIdCarRental {

				if carrentalDetails == nil {
					return ""
				}

				return carrentalDetails.GetCancelPolicies()
			}

			if bookingReport.ProductTypeId == repository.ProductTypeIdMultiTour {

				if multitourDetails == nil {
					return ""
				}

				return multitourDetails.GetCancelPolicies()
			}

			return bookingReport.BookingDetails.CancelPolicies
		}(),

		BookingReportUser: &model.BookingReportUser{
			FirstName: bookingReport.AgentFirstName,
			LastName:  bookingReport.AgentLastName,
		},

		Customer: &model.Customer{
			FillName: bookingReport.CustomerFullName,
		},

		Hotel: func() *model.Hotel {

			if bookingReport.ProductTypeId == repository.ProductTypeIdHotel {
				return &model.Hotel{
					Name:    bookingReport.HotelName,
					Address: bookingReport.HotelAddress,
				}
			}

			if bookingReport.ProductTypeId == repository.ProductTypeIdTransfer {
				return &model.Hotel{
					Name:    "Transfer",
					Address: "",
				}
			}

			if bookingReport.ProductTypeId == repository.ProductTypeIdAttraction {
				return &model.Hotel{
					Name:    "Attraction",
					Address: "",
				}
			}
			if bookingReport.ProductTypeId == repository.ProductTypeIdCarRental {
				return &model.Hotel{
					Name:    "Car Rental",
					Address: "",
				}
			}
			if bookingReport.ProductTypeId == repository.ProductTypeIdMultiTour {
				return &model.Hotel{
					Name:    "Multi-day Tour",
					Address: "",
				}
			}

			return &model.Hotel{
				Name:    "",
				Address: "",
			}
		}(),

		Room: &model.Room{
			Name:              bookingReport.RoomName,
			IncludesBreakfast: bookingReport.BookingDetails.Breakfast,
		},

		Rooms: func() []*model.Room {

			rooms := []*model.Room{}

			for _, room := range bookingReport.BookingDetails.Rooms {

				rooms = append(rooms, &model.Room{
					Guests: func() []*model.Guest {

						guests := []*model.Guest{}

						for _, _ = range room.Guests {
							guests = append(guests, &model.Guest{})
						}

						return guests
					}(),
				})
			}

			return rooms
		}(),

		TransferInfo: func() *model.TransferInfo {

			if bookingReport.TransferInfo == "" {
				return nil
			}

			details := &model.TransferDetails{}
			json.Unmarshal([]byte(bookingReport.TransferInfo), &details)

			transferInfo := &model.TransferInfo{
				PickupOneway:       details.BookingRequest.PickupOneway,
				NoAdults:           details.BookingRequest.Request.Transfers[0].NoAdults,
				NoChildren:         details.BookingRequest.Request.Transfers[0].NoChildren,
				NoInfants:          details.BookingRequest.Request.Transfers[0].NoInfants,
				NoPax:              (details.BookingRequest.Request.Transfers[0].NoAdults + details.BookingRequest.Request.Transfers[0].NoChildren + details.BookingRequest.Request.Transfers[0].NoInfants),
				FromDetails:        details.BookingRequest.Request.Transfers[0].FromDetails,
				ToDetails:          details.BookingRequest.Request.Transfers[0].ToDetails,
				CancellationPolicy: m.TransferBookingRepository.GenerateCancellationPolicyText(utils.ConvertISOStringToDate(details.BookingRequest.PickupOneway)),
			}
			return transferInfo
		}(),

		AttractionInfo: func() *model.AttractionInfo {

			if activityDetails == nil {
				return nil
			}

			attractionInfo := &model.AttractionInfo{Name: fmt.Sprintf("Attraction - %s", activityDetails.GetName())}

			return attractionInfo
		}(),

		CarRentalInfo: func() *model.CarRentalInfo {

			if carrentalDetails == nil {
				return nil
			}

			carRentalInfo := &model.CarRentalInfo{Name: fmt.Sprintf("Car Rental - %s", carrentalDetails.GetNameBasic())}

			return carRentalInfo
		}(),

		MultiTourInfo: func() *model.MultiTourInfo {

			if multitourDetails == nil {
				return nil
			}

			multitourInfo := &model.MultiTourInfo{Name: fmt.Sprintf("MultiTour - %s", multitourDetails.GetNameBasic())}

			return multitourInfo
		}(),

		PaymentRef: func() string {

			if bookingReport.PaymentRef.Valid {
				return bookingReport.PaymentRef.String
			}

			return ""
		}(),

		PaymentType: func() string {

			if bookingReport.PaymentType.Valid {
				return bookingReport.PaymentType.String
			}

			return ""
		}(),
	}

	return item
}

/*

type BookingReportResponse struct {
	Id               int `json:"id"`
	BookingGroupCode int `json:"booking_group_code"`
	BookingRef       int `json:"booking_ref"`

	Customer *Customer `json:"customer"`
	Hotel    *Hotel    `json:"hotel"`
	Room     *Room     `json:"rooms"`

	CheckIn           string             `json:"check_in"`
	Nights            int                `json:"nights"`
	Total             float32            `json:"total"`
	CommissionPayout  float32            `json:"commission_payout"`
	ProviderId        int                `json:"provider_id"`
	BookingReportUser *BookingReportUser `json:"agent"`

	CreatedAt string `json:"created_at"`

	CancelPolicies string `json:"cancel_policies"`
	SpecialRequest string `json:"special_request"`

	StatusDisplay string `json:"status_display"`


*/
