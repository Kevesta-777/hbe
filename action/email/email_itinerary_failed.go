package email

import (
	"fmt"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strings"

	. "github.com/ahmetb/go-linq"
)

type ItineraryEmailInfo struct {
	Subject        string
	SubjectPostfix string
	ContentItems   []string

	Profile          *repository.Profile
	AffiliateProfile *repository.AffiliateProfile
	Itinerary        *repository.Itinerary
}

func (m *EmailAction) GenerateItineraryEmailInfo(itineraryId int) *ItineraryEmailInfo {

	itinerary := m.BookingItineraryRepository.Get(itineraryId)
	// before:  ListByItineraryId
	itinerary.Bookings = m.BookingRepository.ListAllProductsByItineraryId(itineraryId, []int{
		repository.BookingStatusNew,
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryDeferredNew,
		repository.BookingStatusItineraryDraftExpired,
		repository.BookingStatusItineraryDraftUnavailable,
		repository.BookingStatusItineraryCustomerSelectedDates,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
	})

	if len(itinerary.Bookings) == 0 {
		return nil
	}

	info := &ItineraryEmailInfo{
		Itinerary:        itinerary,
		Profile:          m.ProfileRepository.Get(itinerary.ProfileId, false),
		AffiliateProfile: m.AffiliateProfileRepository.Get(itinerary.Bookings[0].AffiliateProfileId),
		ContentItems:     []string{},
	}

	AddItem := func(item string) {
		info.ContentItems = append(info.ContentItems, item)
	}

	AddItem(fmt.Sprintf("<b>Itinerary %s Information</b>", info.Itinerary.Code))

	if itinerary.PaidAt.Valid {

		AddItem(fmt.Sprintf("<font color='red'>PAYMENT has been received at %s ,  Payment Reference is [%s]</font>",
			itinerary.PaidAt.Time.Format(utils.LayoutYYYYMMDDHHMMSS), itinerary.PaymentRef))
	} else {

		AddItem("<font color='red'>ATTENTION: PAYMENT IS MISSING</font>")
	}

	AddItem(fmt.Sprintf("%d %s in Itinerary", len(itinerary.Bookings), utils.Plural("Booking", len(itinerary.Bookings))))

	counter := From(itinerary.Bookings).Where(func(item interface{}) bool {
		return item.(*repository.Booking).Status == repository.BookingStatusConfirmed
	}).Count()
	AddItem(fmt.Sprintf("%d %s Confirmed", counter, utils.Plural("Booking", counter)))

	counter = From(itinerary.Bookings).Where(func(item interface{}) bool {
		return item.(*repository.Booking).Status == repository.BookingStatusNew
	}).Count()
	AddItem(fmt.Sprintf("%d %s Failed / New", counter, utils.Plural("Booking", counter)))

	counter = From(itinerary.Bookings).Where(func(item interface{}) bool {
		return item.(*repository.Booking).Status == repository.BookingStatusItineraryDeferredNew
	}).Count()
	AddItem(fmt.Sprintf("%d %s BNPL Pending", counter, utils.Plural("Booking", counter)))

	counter = From(itinerary.Bookings).Where(func(item interface{}) bool {
		return item.(*repository.Booking).Status == repository.BookingStatusItineraryHold
	}).Count()
	AddItem(fmt.Sprintf("%d Held %s", counter, utils.Plural("Booking", counter)))

	counter = From(itinerary.Bookings).Where(func(item interface{}) bool {
		return item.(*repository.Booking).Status == repository.BookingStatusItineraryDeferred
	}).Count()
	AddItem(fmt.Sprintf("%d BNPL Confirmed %s", counter, utils.Plural("Booking", counter)))

	for _, booking := range itinerary.Bookings {
		if booking.Status == repository.BookingStatusNew || booking.Status == repository.BookingStatusItineraryDraft {
			var provider = m.ProviderRepository.Get(booking.ProviderId)
			if provider != nil {
				info.SubjectPostfix += fmt.Sprintf("%s ", strings.ToUpper(provider.Name))
			}
			break
		}
	}

	counter = From(itinerary.Bookings).Where(func(item interface{}) bool {
		booking := item.(*repository.Booking)
		return booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryDraftExpired ||
			booking.Status == repository.BookingStatusItineraryDraftUnavailable ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection
	}).Count()
	AddItem(fmt.Sprintf("%d Draft %s", counter, utils.Plural("Booking", counter)))

	statusOrderIndexMap := map[int]int{
		repository.BookingStatusNew:                                0,
		repository.BookingStatusItineraryDeferredNew:               0,
		repository.BookingStatusItineraryDraft:                     1,
		repository.BookingStatusItineraryCustomerSelectedDates:     1,
		repository.BookingStatusItineraryCustomerSubmitedSelection: 1,
		repository.BookingStatusItineraryHold:                      2,
		repository.BookingStatusItineraryDeferred:                  2,
		repository.BookingStatusConfirmed:                          3,

		repository.BookingStatusItineraryDraftExpired:     0,
		repository.BookingStatusItineraryDraftUnavailable: 0,
	}

	statusNameIndexMap := map[int]string{
		repository.BookingStatusNew:                  "NEW",
		repository.BookingStatusItineraryDraft:       "ITINERARY DRAFT",
		repository.BookingStatusItineraryHold:        "HELD",
		repository.BookingStatusItineraryDeferredNew: "BNPL PENDING",
		repository.BookingStatusItineraryDeferred:    "BNPL CONFIRMED",
		repository.BookingStatusConfirmed:            "CONFIRMED",

		repository.BookingStatusItineraryCustomerSelectedDates:     "CUSTOMER SELECTED DATES",
		repository.BookingStatusItineraryCustomerSubmitedSelection: "CUSTOMER SUBMITTED ITINERARY",

		repository.BookingStatusItineraryDraftExpired:     "DRAFT EXPIRED",
		repository.BookingStatusItineraryDraftUnavailable: "DRAFT UNAVAILABLE",
	}

	AddItem("<b>Bookings</b>")

	From(itinerary.Bookings).OrderBy(func(item interface{}) interface{} {
		return statusOrderIndexMap[item.(*repository.Booking).Status]
	}).ToSlice(&itinerary.Bookings)

	for _, booking := range itinerary.Bookings {

		var status string = "UNEXPECTED"

		if _, ok := statusNameIndexMap[booking.Status]; ok {
			status = statusNameIndexMap[booking.Status]
		}

		productType := "HOTEL"

		if booking.ProductTypeId == repository.ProductTypeIdTransfer {
			productType = "TRANSFER"
		} else if booking.ProductTypeId == repository.ProductTypeIdAttraction {
			productType = "ATTRACTION"
		} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {
			productType = "CARRENTAL"
		} else if booking.ProductTypeId == repository.ProductTypeIdMultiTour {
			productType = "MULTITOUR"
		}

		AddItem(fmt.Sprintf("Booking %d (%s) is in Status: %s", booking.BookingId, productType, status))
	}

	return info
}

func (m *EmailAction) AdminItineraryConfirmationFailed(itineraryId int, subject string) {

	template := resource.CreateAdminEmailItineraryFailureTemplate()

	data := m.GenerateItineraryEmailInfo(itineraryId)

	if data == nil {
		return
	}

	fmt.Printf("data %v \n", data)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	// fmt.Printf("output %s \n", output)

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := utils.ConvertToEmailAddresses(utils.GetSupportEmails(data.Profile.Id))

	emailToAdmins := utils.ConvertToEmailAddresses(utils.GetAdminEmails(data.Profile.Id))

	From(emailTos).Union(From(emailToAdmins)).ToSlice(&emailTos)

	//subject := fmt.Sprintf("Booking Confirmation #%d for %s", data.Booking.BookingId, data.Booking.CustomerName)

	subject = strings.Replace(subject, "<<itinerary_code>>", data.Itinerary.Code, -1)

	if data.SubjectPostfix != "" {
		subject = fmt.Sprintf("%s %s", subject, data.SubjectPostfix)
	}

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: ".", //subject,
		},
		[]*utils.EmailAttachment{},
	)

}

func (m *EmailAction) AdminItineraryNew(itineraryId int) {

	m.AdminItineraryConfirmationFailed(itineraryId, "ACTION REQUIRED: Itinerary <<itinerary_code>> is in NEW.")
}

func (m *EmailAction) AdminItineraryHoldFailed(itineraryId int) {

	m.AdminItineraryConfirmationFailed(itineraryId, "ACTION REQUIRED: Itinerary <<itinerary_code>> failed to HOLD.")
}

func (m *EmailAction) AdminBookingHoldFailed(itineraryId int, bookingId int) {

	m.AdminItineraryConfirmationFailed(itineraryId, fmt.Sprintf("CHECK WITH SUPPLIER (agent message was that it was not confirmed): Booking %d failed to HOLD, Itinerary <<itinerary_code>>.", bookingId))
}

func (m *EmailAction) AdminTransferBookingHoldFailed(itineraryId int, transferBookingId int) {

	m.AdminItineraryConfirmationFailed(itineraryId, fmt.Sprintf("CHECK WITH SUPPLIER (agent message was that it was not confirmed): Transfer Booking %d failed to HOLD, Itinerary <<itinerary_code>>.", transferBookingId))
}

func (m *EmailAction) AdminAttractionBookingHoldFailed(itineraryId int, bookingId int) {

	m.AdminItineraryConfirmationFailed(itineraryId, fmt.Sprintf("CHECK WITH SUPPLIER (agent message was that it was not confirmed): Attraction Booking %d failed to HOLD, Itinerary <<itinerary_code>>.", bookingId))
}

func (m *EmailAction) AdminCarRentalBookingHoldFailed(itineraryId int, bookingId int) {

	m.AdminItineraryConfirmationFailed(itineraryId, fmt.Sprintf("CHECK WITH SUPPLIER (agent message was that it was not confirmed): Car Rental Booking %d failed to HOLD, Itinerary <<itinerary_code>>.", bookingId))
}
