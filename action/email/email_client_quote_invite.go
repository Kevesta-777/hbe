package email

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strings"
)

func (m *EmailAction) SendAttractionQuoteInviteToClient(email, name string, merchpageClient *repository.MerchpageClient) {
	merchpage := m.MerchpageRepository.Get(merchpageClient.MerchPageId)
	if merchpage == nil {
		return
	}

	merchPageDb, err := model.NewMerchPageDb(merchpage)
	if err != nil {
		return
	}

	merchpageDetail := merchPageDb.PageDetails
	attractions := []*repository.ActivitySimple{}
	for _, item := range merchpageDetail.PageConfiguratons {
		for _, productId := range item.ProductIds {
			if productId.TypeId == 3 { //attraction
				attractionIndex := m.AttractionIndexRepository.Get(productId.Id)
				if attractionIndex != nil && attractionIndex.DetailsJson != "" {
					var activityIndexDetails repository.ActivityIndexDetails
					err := json.Unmarshal([]byte(attractionIndex.DetailsJson), &activityIndexDetails)
					if err != nil {
						fmt.Printf("Cannot parse request json : %s", err)
					} else {
						attractions = append(attractions, activityIndexDetails.ActivitySimple)
					}
				}
			}
		}
	}

	booking := m.BookingRepository.Get(merchpageClient.BookingId)
	startDate := booking.CheckIn.AddDate(0, 0, 1).Format("2006-01-02")

	room := booking.BookingDetails.Rooms[0]
	childrenAges := []string{}
	for i := 0; i < room.Children; i++ {
		age := 10
		if len(room.Guests) >= room.Adults+i {
			age = room.Guests[room.Adults+i].Age
		}
		childrenAges = append(childrenAges, fmt.Sprintf("%d", age))
	}

	agency := m.AgencyRepository.Get(merchpageClient.AgencyId)
	user := m.UserRepository.Get(merchpageClient.UserId)

	// logo
	logos := []string{}

	var agencySetting = m.AgencyRepository.GetSettings(agency.Id)

	if agencySetting != nil && agencySetting.AgencyLogo != nil && agencySetting.AgencyLogo.Url != "" {
		logos = append(logos, agencySetting.AgencyLogo.Url)
	}

	if len(logos) == 0 && user != nil && user.UserSettings.HasAvatar() {

		logos = append(logos, user.UserSettings.Avatar.ImgUrl)
	}

	if len(logos) == 0 && !agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar() {

		affiliateProfile := m.AffiliateProfileRepository.Get(agency.AffiliateProfileId)
		if affiliateProfile != nil && affiliateProfile.AffiliateProfileDetails != nil && affiliateProfile.AffiliateProfileDetails.LogoVoucher != "" {

			logos = append(logos, affiliateProfile.AffiliateProfileDetails.LogoVoucher)
		}
	}

	if len(logos) == 0 {
		agencyDb, err := model.NewAgencyDbFromAgency(agency)
		if err == nil && agencyDb.Details != nil && agencyDb.Details.LogoLibrary != nil {
			for _, logo := range agencyDb.Details.LogoLibrary.Items {
				logos = append(logos, logo.Url)
			}
		}
	}

	merchpageDestination := m.MerchpageDestinationRepository.GetByMerchPageId(merchpageClient.MerchPageId)

	type ActivityInfo struct {
		Name        string
		ContentName string
		Image       string
		Summary     string
	}

	var data struct {
		CustomerName string
		Url          string
		AgencyLogo   string

		Activities        []*ActivityInfo
		DestinationDetail *repository.MerchpageDestinationSection
	}

	profile := m.ProfileRepository.Get(booking.ProfileId, true)
	websiteUrl := profile.Variables[repository.WebSiteUrlEnum]

	url := fmt.Sprintf("%s/AttractionQuote/%s?id=%s&adults=%d&children=%d&startDate=%s&childrenAges=%s", websiteUrl.Value, agency.Name, merchpageClient.PageUuid, room.Adults, room.Children, startDate, strings.Join(childrenAges, ","))

	data.Url = url
	data.Activities = []*ActivityInfo{}
	for _, activity := range attractions {
		var image string
		for _, item := range activity.Content.Images[0].Urls {
			if item.SizeType == "XLARGE" || item.SizeType == "LARGE2" {
				image = item.Resource
				break
			}
		}

		summary := activity.Content.Summary
		if summary == "" {
			summary = activity.Content.Description
		}
		data.Activities = append(data.Activities, &ActivityInfo{
			Name:        activity.Name,
			ContentName: activity.Content.Name,
			Summary:     summary,
			Image:       image,
		})
	}
	data.DestinationDetail = merchpageDestination.DestinationDetails.Destination

	if data.DestinationDetail != nil {
		data.DestinationDetail.SectionOne.Header = strings.ReplaceAll(data.DestinationDetail.SectionOne.Header, "<<guest_name>>", name)
		data.DestinationDetail.SectionFive.Body = strings.ReplaceAll(data.DestinationDetail.SectionFive.Body, "<<agent_name>>", user.FirstName)
		data.DestinationDetail.SectionFive.Body = strings.ReplaceAll(data.DestinationDetail.SectionFive.Body, "<<agency_name>>", agency.Name)
	}

	if len(logos) > 0 {
		data.AgencyLogo = logos[0]
	}

	affiliateProfile := m.AffiliateProfileRepository.Get(booking.AffiliateProfileId)

	var template = resource.CreateClientQuoteInviteTemplate()
	output, err := ExecuteTemplate(template, &data)
	// fmt.Println("output", output)

	if err != nil {
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(profile, affiliateProfile)
	emailTos := []*utils.EmailAddress{}

	emailTos = append(emailTos, &utils.EmailAddress{
		Email: email,
	})

	subject := "Discover Exciting Local Attractions for Your Upcoming Stay!"

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: subject,
		},
		[]*utils.EmailAttachment{},
	)

}
