package action

import (
	"encoding/json"
	"fmt"
	"regexp"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
	uuid "github.com/satori/go.uuid"
)

func (m *ItineraryCustomerUrlAction) CreateItineraryDefaultQuota(request *model.RequestItineraryDefaultQuota) (*model.ResponseItineraryCustomerUrlStep1Confirm, error) {
	//var totalPrice float32 = 0
	newPrices := []*repository.NewPriceInfo{}

	itinerary := m.ItineraryAction.GetItineraryForQuote(request.ItineraryId)

	newItinerary := m.ItineraryAction.ConvertItineraryForCustomer(itinerary, newPrices)

	firstCheckIn := itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
	minStartDate := time.Now().AddDate(0, 0, 1).Format(utils.LayoutYYYYMMDD)
	itineraryStartDate := firstCheckIn
	itineraryEndDate := itinerary.FirstCheckIn.Time.AddDate(0, 0, 1).Format(utils.LayoutYYYYMMDD)
	if firstCheckIn < minStartDate {
		itineraryStartDate = minStartDate
		itineraryEndDate = time.Now().AddDate(0, 0, 2).Format(utils.LayoutYYYYMMDD)
	}

	var total float32 = 0
	var firstBooking *repository.Booking = nil
	var hotelBookings = []string{}
	var attractionBookings = []string{}
	var multiTourBookings = []string{}
	var multiTourSummary string = ""
	for _, booking := range itinerary.Bookings {
		if firstBooking == nil || firstBooking.CheckInDisplay > booking.CheckInDisplay {
			firstBooking = booking
		}
		total += booking.Total

		nightsString := "Nights"
		if booking.Nights == 1 {
			nightsString = "Night"
		}
		hotelBookings = append(hotelBookings, fmt.Sprintf("%d %s at %d Star %s", booking.Nights, nightsString, int(booking.Hotel.StarRating), booking.Hotel.Name))
	}
	for _, booking := range itinerary.TransferBookings {
		total += booking.TotalPrice
	}
	for _, booking := range itinerary.AttractionBookings {
		if firstBooking == nil || firstBooking.CheckInDisplay > booking.CheckInDisplay {
			firstBooking = booking
		}
		total += booking.Total

		attraction, err := model.NewAttractionBookingDbFromBooking(firstBooking)
		if err == nil && attraction != nil && attraction.Details != nil && attraction.Details.ActivityDetail != nil {
			attractionBookings = append(attractionBookings, attraction.Details.ActivityDetail.DestinationName)
		}
	}
	for _, booking := range itinerary.MultiTourBookings {
		if firstBooking == nil || firstBooking.CheckInDisplay > booking.CheckInDisplay {
			firstBooking = booking
		}
		total += booking.Total

		multitour, err := model.NewMultiTourBookingDbFromBooking(firstBooking)
		if err == nil && multitour != nil && multitour.Details != nil && multitour.Details.ActivityDetail != nil {
			multiTourBookings = append(multiTourBookings, multitour.Details.ActivityDetail.Title)
			multiTourSummary = multitour.Details.ActivityDetail.Description
		}
	}

	city := ""
	if firstBooking != nil {
		if firstBooking.ProductTypeId == repository.ProductTypeIdHotel {
			city = firstBooking.Hotel.City
		} else if firstBooking.ProductTypeId == repository.ProductTypeIdAttraction {
			attraction, err := model.NewAttractionBookingDbFromBooking(firstBooking)
			if err == nil {
				city = strings.ToLower(attraction.Details.ActivityDetail.DestinationName)
			}
		} else if firstBooking.ProductTypeId == repository.ProductTypeIdMultiTour {
			attraction, err := model.NewMultiTourBookingDbFromBooking(firstBooking)
			if err == nil {
				city = strings.ToLower(attraction.Details.ActivityDetail.GooglePlace.City)
			}
		}
	}

	multipleMode := false

	if itinerary.Status == 113 { //only for templates
		hotelCheckIns := []string{}
		From(itinerary.Bookings).Select(func(iBooking interface{}) interface{} {
			booking := iBooking.(*repository.Booking)
			return booking.CheckInDisplay
		}).ToSlice(&hotelCheckIns)

		if len(hotelCheckIns) > 1 && len(removeDuplicateStr(hotelCheckIns)) < len(hotelCheckIns) {
			multipleMode = true
		}
	}

	packageName := fmt.Sprintf("%s Escape", city)

	if multipleMode {
		packageName = fmt.Sprintf("%s Itinerary", city)
	} else if len(multiTourBookings) > 0 {
		packageName = multiTourBookings[0]
	}

	var descriptions = []string{}

	if multipleMode {
		descriptions = append(descriptions, "Great hotel options for your trip")
		if len(hotelBookings) > 0 {
			descriptions = append(descriptions, strings.Join(hotelBookings, " OR "))
		}
		descriptions = append(descriptions, "Select your date to see the price & availability for each hotel and then select which one you want to book")
	} else {
		if len(hotelBookings) > 0 {
			descriptions = append(descriptions, strings.Join(hotelBookings, " OR "))
		}
		if len(attractionBookings) > 0 {
			descriptions = append(descriptions, "Includes "+strings.Join(attractionBookings, " OR "))
		}
		if len(multiTourBookings) > 0 {
			// descriptions = append(descriptions, "Includes "+strings.Join(multiTourBookings, " OR "))
			regex := regexp.MustCompile(`<p>|<\/p>|¤`)
			filtered := regex.Split(multiTourSummary, -1)

			for _, o := range filtered {
				if strings.Contains(o, "<strong>") && !strings.Contains(o, "TOUR HIGHLIGHT") {
					startIdx := strings.Index(o, "<strong>") + 8
					endIdx := strings.Index(o[startIdx:], ":")
					descriptions = append(descriptions, strings.TrimSpace(o[startIdx:startIdx+endIdx]))
				}
				if strings.Contains(o, "<b>") && !strings.Contains(o, "TOUR HIGHLIGHT") {
					startIdx := strings.Index(o, "<b>") + 3
					endIdx := strings.Index(o[startIdx:], ":")
					descriptions = append(descriptions, strings.TrimSpace(o[startIdx:startIdx+endIdx]))
				}
			}
		}
		if len(itinerary.TransferBookings) > 0 {
			descriptions = append(descriptions, "Includes Transfers")
		}

		if city != "" {
			descriptions = append(descriptions, `Enjoy Wonderful `+city)
		}
		descriptions = append(descriptions, "Great Value")
	}

	showItineraryDateMode := 1
	agentNote := "I think you’ll love this package, and it’s great value. Call me to discuss."
	if itinerary.Status == 113 {
		showItineraryDateMode = 2
		agentNote = "I think all of there options would be great for you, but if you select a date below, you will see the rates for each of the different hotels on your dates."
	}

	logos := []string{}

	var agencySetting = m.AgencyRepository.GetSettings(m.Context.Agency.Id)

	if agencySetting != nil && agencySetting.AgencyLogo != nil && agencySetting.AgencyLogo.Url != "" {
		logos = append(logos, agencySetting.AgencyLogo.Url)
	}

	var user = m.UserRepository.Get(m.Context.User.Id)
	if user != nil && user.UserSettings.HasAvatar() {
		logos = append(logos, user.UserSettings.Avatar.ImgUrl)
	}

	if !m.Context.Agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar() {
		affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)
		if affiliateProfile != nil && affiliateProfile.AffiliateProfileDetails != nil && affiliateProfile.AffiliateProfileDetails.LogoVoucher != "" {
			logos = append(logos, affiliateProfile.AffiliateProfileDetails.LogoVoucher)
		}
	}

	agency := m.AgencyRepository.Get(m.Context.Agency.Id)
	agencyDb, err := model.NewAgencyDbFromAgency(agency)
	if err == nil && agencyDb.Details != nil && agencyDb.Details.LogoLibrary != nil {
		for _, logo := range agencyDb.Details.LogoLibrary.Items {
			logos = append(logos, logo.Url)
		}
	}

	logo := ""
	if len(logos) > 0 {
		logo = logos[0]
	}

	quotaRequest := &model.RequestItineraryCustomerUrlStep1Confirm{
		ItineraryId:                  itinerary.Id,
		UserId:                       request.UserId,
		AgencyId:                     request.AgencyId,
		NewTotal:                     total,
		ShowEachPrice:                false,
		ShowDetail:                   true,
		ShowCancelPolicy:             false,
		ShowTotalPrice:               false,
		ShowAgentNotes:               true,
		ShowCustomerName:             itinerary.Status != 113,
		ShowAddName:                  true,
		ShowAddDescription:           true,
		ShowItineraryDate:            itinerary.Status != 113,
		ShowFlightDetail:             false,
		ShowContentForAnotherElement: false,
		PackageName:                  packageName,
		PackageDescription:           descriptions[0],
		PackageDescription2:          descriptions[1],
		PackageDescription3:          descriptions[2],
		AgentNotes:                   agentNote,
		HoldBooking:                  false,
		AgencyLogo:                   logo,

		MarginPercentage:         12,
		ShowFromPriceForTemplate: false,
		ShowTemplateCustomize:    false,
		ShowMap:                  true,
		ShowIncludeIntro:         false,
		MutlipleHotelMode:        multipleMode,
		ShowIncludeTerms:         false,
		IncludeIntro:             "",
		IncludeTerms:             "",

		ShowItineraryDateMode: showItineraryDateMode,
		TemplateDateOption:    showItineraryDateMode,
		TemplateStartDate:     itineraryStartDate,
		TemplateEndDate:       itineraryEndDate,
	}

	fmt.Println("itineraryStartDate", itineraryStartDate, itineraryEndDate)

	itineraryQuota := m.GenerateItineraryGenerateItineraryQuota(newItinerary, quotaRequest, itineraryStartDate)

	quotaDetailsJsonStr, _ := json.Marshal(itineraryQuota)
	ret := m.ItineraryQuotaRepository.Save(&repository.ItineraryQuota{
		ItineraryId:      newItinerary.Id,
		AgencyId:         request.AgencyId,
		UserId:           request.UserId,
		SharedUserId:     request.UserId,
		QuotaDetailsJson: string(quotaDetailsJsonStr),
		CreatedAt:        time.Now().UTC(),
		QuotaGuid:        fmt.Sprintf("%s", uuid.Must(uuid.NewV4())),
		IsDefault:        false,
		CustomizeStep:    1,
	})

	if m.Context.Agency != nil {
		affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

		if affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates {
			m.ItineraryQuotaRepository.UpdateDefaultQuotaByUser(ret.Id, ret.ItineraryId, ret.AgencyId, request.UserId)
		} else {
			m.ItineraryQuotaRepository.UpdateDefaultQuota(ret.Id, ret.ItineraryId, ret.AgencyId)
		}
	}

	return &model.ResponseItineraryCustomerUrlStep1Confirm{
		Id:         ret.Id,
		Guid:       ret.QuotaGuid,
		AgencyName: agency.Name,
	}, nil
}

func removeDuplicateStr(strSlice []string) []string {
	allKeys := make(map[string]bool)
	list := []string{}
	for _, item := range strSlice {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}
