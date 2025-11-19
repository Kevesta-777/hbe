package hotelprovidercontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"roomres/model/hotelprovidercontent"
	"roomres/model/rapid"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	ProviderIdRapid        = 18
	ProviderIdRapidPkg     = 19
	ProviderIdHotelCollect = 23
)

func (m *HotelProviderContentAction) UpdateHotelNameSearchIndex() {

	m.HotelRepository.UpdateHotelNameSearchIndex()
}

func (m *HotelProviderContentAction) ImportRapidHotelData(suppressHotelNameUpdate bool, hotelData string) {

	var hotel *rapid.Hotel

	err := json.Unmarshal([]byte(hotelData), &hotel)

	if err != nil || hotel == nil || !hotel.Valid() {

		fmt.Printf("error parsing %s / %s \n", hotelData, err)

		return
	}

	/*
		var includedHotels = map[string]int{
			"rap_11553627": 1,
			"rap_15447022": 1,
			"rap_171924":   1,
			"rap_17288":    1,
			"rap_18252889": 1,
			"rap_19":       1,
			"rap_20":       1,
			"rap_21126950": 1,
			"rap_23515":    1,
			"rap_25831128": 1,
			"rap_27705619": 1,
		}

		if _, ok := includedHotels[fmt.Sprintf("rap_%s", hotel.PropertyId)]; !ok {
			return
		}

		fmt.Println("Processing ", fmt.Sprintf("rap_%s", hotel.PropertyId), " hotel")
	*/

	hotelContents := m.HotelProviderContentRepository.ListShortByProviderHotelRef(ProviderIdRapid, fmt.Sprintf("rap_%s", hotel.PropertyId))
	hotelContentsIndexed := map[int]*repository.HotelProviderContent{}

	for _, content := range hotelContents {
		hotelContentsIndexed[content.ContentItemEnum] = content
	}

	var findContentItem = func(contentItemEnum int) *repository.HotelProviderContent {

		if content, ok := hotelContentsIndexed[contentItemEnum]; ok {
			return content
		}

		return nil
	}

	{
		var extract = m.ExtractGeneral(hotel)

		if extract != nil {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_General,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_General)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}
		}
	}

	{
		var extract = m.ExtractPolicy(hotel)

		if extract != nil {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_HotelPolicies,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_HotelPolicies)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}
		}
	}

	{
		var extract = m.ExtractWebContent(hotel)

		if extract != nil {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_WebSite,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_WebSite)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {

				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}

			if suppressHotelNameUpdate {
				m.UpdateHotelRecord(ProviderIdRapid, extract)
			} else {
				var hotelContent = m.GetWebsiteContent(ProviderIdRapid, fmt.Sprintf("rap_%s", hotel.PropertyId))

				if hotelContent.Name != extract.Name {
					m.UpdateHotelRecord(ProviderIdRapid, extract)
				}
			}
		}
	}

	{
		var extract = m.ExtractWebsiteDescription(hotel)

		if extract != nil {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_WebSiteDescription,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_WebSiteDescription)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}
		}
	}

	{
		var extract = m.ExtractDescriptions(hotel)

		if extract != nil && len(extract.Descriptions) > 0 {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_Description,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_Description)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}

		}
	}

	{
		var extract = m.ExtractDestinations(hotel)

		if extract != nil && len(extract.Destinations) > 0 {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_Destinations,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_Destinations)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}
		}
	}

	{
		var extract = m.ExtractImages(hotel)

		if extract != nil && len(extract.Images) > 0 {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_Images,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_Images)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}

		}
	}

	{
		var extract = m.ExtractFacilities(hotel)

		if extract != nil && len(extract.Facilities) > 0 {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_Facilities,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_Facilities)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}

		}
	}

	{
		var extract = m.ExtractRooms(hotel)

		if extract != nil && len(extract.Rooms) > 0 {

			itemData, _ := json.Marshal(extract)

			item := &repository.HotelProviderContent{
				ProviderId:      ProviderIdRapid,
				HotelRef:        fmt.Sprintf("rap_%s", hotel.PropertyId),
				ContentItemEnum: repository.ContentItemEnum_Rooms,
				ContentItemData: string(itemData),
				UpdatedAt:       time.Now().UTC(),
			}

			var current = findContentItem(repository.ContentItemEnum_Rooms)

			if current == nil {
				m.HotelProviderContentRepository.Create(item)
			} else {
				current.ContentItemData = item.ContentItemData
				current.UpdatedAt = item.UpdatedAt
				m.HotelProviderContentRepository.UpdateData(current)
			}

		}
	}

}

func (m *HotelProviderContentAction) ExtractPolicy(hotel *rapid.Hotel) *hotelprovidercontent.Policy {

	policy := &hotelprovidercontent.Policy{}

	policy.CombinedNotes = ""

	policy.CheckInInstructions = generateCheckInInstructionStr(hotel)
	policy.SpecialCheckInInstructions = generateSpecialInstructionStr(hotel)
	policy.Fees = generateSpecialFeesText(hotel)
	policy.Policies = generatePolicyText(hotel)

	return policy
}

func generatePolicyText(property *rapid.Hotel) string {

	res := ""
	if property.Policies != nil && property.Policies.KnowBeforeYouGo != "" {
		res = "Know before you go: " + property.Policies.KnowBeforeYouGo + "<br/>"
	}

	return res

}

func generateSpecialFeesText(property *rapid.Hotel) string {

	res := ""
	if property.Fees != nil {
		res += "Mandatory: " + property.Fees.Mandatory + "<br/>"
		res += "Optional: " + property.Fees.Optional + "<br/>"
	}
	return res

}

func generateSpecialInstructionStr(property *rapid.Hotel) string {

	res := ""

	if property.Policies != nil && property.Policies.KnowBeforeYouGo != "" {
		res += "Know before you go: " + property.Policies.KnowBeforeYouGo + "<br/>"
	}

	if property.CheckIn != nil {
		res += property.CheckIn.SpecialInstructions
	}

	return res
}

func generateCheckInInstructionStr(property *rapid.Hotel) string {
	res := ""

	if property.CheckIn != nil && property.CheckIn.Hour24 != "" {
		res = "24-hour check-in <br/>"
	}
	if property.CheckIn != nil && property.CheckIn.BeginTime != "" && property.CheckIn.EndTime != "" {
		res += "Check In from: " + property.CheckIn.BeginTime + "  Check In till: " + property.CheckIn.EndTime + "<br/><br/>"
	}
	if property.CheckOut != nil && property.CheckOut.Time != "" {
		res += "Check Out Time: " + property.CheckOut.Time + "<br/><br/>"
	}
	if property.CheckIn != nil && property.CheckIn.MinAge > 0 {
		res += "Minimum Guest age: " + strconv.Itoa(property.CheckIn.MinAge) + "<br/><br/>"
	}
	// res += "Extra-person charges may apply and vary <br/>"

	if property.CheckIn != nil {
		res += property.CheckIn.Instructions
	}

	return res
}

func (m *HotelProviderContentAction) ExtractGeneral(hotel *rapid.Hotel) *hotelprovidercontent.General {

	general := &hotelprovidercontent.General{}

	general.Name = hotel.Name

	if hotel.Ratings != nil && hotel.Ratings.Property != nil {
		general.StarRating = hotel.Ratings.Property.Rating
	}

	if hotel.Category != nil {
		general.Category = hotel.Category.Id
	}

	if hotel.Phone != "" {
		general.Phones = append(general.Phones, hotel.Phone)
	}

	if hotel.Location != nil && hotel.Location.Coordinates != nil {
		general.Latitude = float32(hotel.Location.Coordinates.Latitude)
		general.Longitude = float32(hotel.Location.Coordinates.Longitude)
	}

	general.Image, general.Thumbnail = m.ExtractDefaultImageUrl(hotel)

	return general
}

func (m *HotelProviderContentAction) ExtractDescriptions(hotel *rapid.Hotel) *hotelprovidercontent.Descriptions {

	descriptions := &hotelprovidercontent.Descriptions{}

	if hotel.Descriptions == nil || len(hotel.Descriptions) == 0 {
		return descriptions
	}

	for descriptionType, descriptionBody := range hotel.Descriptions {

		descriptions.Descriptions = append(descriptions.Descriptions, &hotelprovidercontent.Description{
			Type: descriptionType,
			Body: descriptionBody,
		})
	}

	return descriptions
}

func (m *HotelProviderContentAction) ExtractFacilities(hotel *rapid.Hotel) *hotelprovidercontent.Facilities {

	facilities := &hotelprovidercontent.Facilities{}

	if hotel.Amenities != nil {
		for _, amenity := range hotel.Amenities {

			facilities.Facilities = append(facilities.Facilities, &hotelprovidercontent.Facility{
				Code:     amenity.Id,
				Name:     amenity.Name,
				Value:    amenity.Value,
				Category: "",
				Url:      "",
			})
		}
	}

	if hotel.Rooms != nil {

		uniqueRoomFacilities := map[string]*hotelprovidercontent.Facility{}

		for _, room := range hotel.Rooms {

			if room.Amenities != nil {

				for _, amenity := range room.Amenities {

					if _, ok := uniqueRoomFacilities[amenity.Id]; !ok {

						uniqueRoomFacilities[amenity.Id] = &hotelprovidercontent.Facility{
							Code: amenity.Id,
						}
					}
				}
			}
		}

		for _, facility := range uniqueRoomFacilities {

			facilities.CombinedRoomFacilities = append(facilities.CombinedRoomFacilities, facility)
		}
	}

	return facilities
}

func (m *HotelProviderContentAction) ExtractDestinations(hotel *rapid.Hotel) *hotelprovidercontent.Destinations {

	destinations := &hotelprovidercontent.Destinations{}

	if hotel.Address == nil {
		return destinations
	}

	address := &hotelprovidercontent.Destination{}

	destinations.Destinations = append(destinations.Destinations, address)

	address.Address1 = hotel.Address.Line1
	address.Address2 = hotel.Address.Line2
	address.City = hotel.Address.City
	address.CountryCode = hotel.Address.CountryCode
	address.Country = hotel.Address.CountryCode
	address.PostalCode = hotel.Address.PostalCode

	return destinations
}

func (m *HotelProviderContentAction) ExtractRooms(hotel *rapid.Hotel) *hotelprovidercontent.Rooms {

	rooms := &hotelprovidercontent.Rooms{}

	if hotel.Rooms == nil || len(hotel.Rooms) == 0 {
		return rooms
	}

	for _, room := range hotel.Rooms {

		r := &hotelprovidercontent.Room{
			Name:        room.Name,
			Code:        room.Id,
			Description: room.Name,
		}

		if room.Occupancy != nil && room.Occupancy.MaxAllowed != nil {

			r.MaxOccupancy = &hotelprovidercontent.MaxOccupancy{
				Total:    room.Occupancy.MaxAllowed.Total,
				Children: room.Occupancy.MaxAllowed.Children,
				Adults:   room.Occupancy.MaxAllowed.Adults,
			}
		}

		if room.Area != nil {

			r.RoomSize = &hotelprovidercontent.RoomSize{
				SquareMeters: room.Area.SquareMeters,
				SquareFeets:  room.Area.SquareFeet,
			}
		}

		if room.Views != nil {
			for _, view := range room.Views {

				r.Views = append(r.Views, &hotelprovidercontent.RoomView{
					Id:   view.Id,
					Name: view.Name,
				})
			}
		}

		if room.Descriptions != nil {
			r.OverviewFormatted = room.Descriptions.Overview
		}

		if room.Occupancy != nil && room.Occupancy.MaxAllowed != nil {
			r.MaxPax = room.Occupancy.MaxAllowed.Total
			r.MaxAdults = room.Occupancy.MaxAllowed.Adults
			r.MinChildren = room.Occupancy.MaxAllowed.Children
		}

		if room.Images != nil {

			for _, image := range room.Images {

				roomImage := &hotelprovidercontent.RoomImage{
					Primary: image.HeroImage,
					Caption: image.Caption,
					Urls:    []*hotelprovidercontent.RoomImageUrl{},
				}

				for size, link := range image.Links {

					roomImage.Urls = append(roomImage.Urls, &hotelprovidercontent.RoomImageUrl{
						ImageUrl: link.Href,
						Size:     size,
					})
				}

				r.Images = append(r.Images, roomImage)
			}

		}

		if room.Amenities != nil {

			for _, amenity := range room.Amenities {

				r.Amenities = append(r.Amenities, &hotelprovidercontent.Amenity{
					Id:    amenity.Id,
					Name:  amenity.Name,
					Value: amenity.Value,
				})
			}
		}

		if room.BedGroups != nil && len(room.BedGroups) > 0 {

			for _, group := range room.BedGroups {

				rbg := &hotelprovidercontent.Room{
					Name:              fmt.Sprintf("%s - %s", r.Name, group.Description),
					Code:              r.Code,
					TypeName:          "",
					Description:       fmt.Sprintf("%s - %s", r.Description, group.Description),
					MaxAdults:         r.MaxPax,
					MaxChildren:       r.MaxChildren,
					MaxPax:            r.MaxPax,
					Images:            r.Images,
					Amenities:         r.Amenities,
					OverviewFormatted: r.OverviewFormatted,
					Views:             r.Views,
					RoomSize:          r.RoomSize,
					MaxOccupancy:      r.MaxOccupancy,
				}

				rooms.Rooms = append(rooms.Rooms, rbg)
			}
		} else {
			rooms.Rooms = append(rooms.Rooms, r)
		}
	}

	return rooms
}

func (m *HotelProviderContentAction) ExtractWebsiteDescription(hotel *rapid.Hotel) *hotelprovidercontent.WebsiteDescriptionHotelContent {

	if hotel.Descriptions == nil {
		return nil
	}

	var fullDescription bytes.Buffer
	var addItem = func(itemHeader, itemDisplayHeader string) {

		if itemText, ok := hotel.Descriptions[itemHeader]; ok {

			itemTextGood := strings.TrimSpace(itemText)

			if itemTextGood == "" {
				return
			}

			fullDescription.WriteString(fmt.Sprintf("<p><b>%s</b> <br />%s</p>", itemDisplayHeader, itemTextGood))
		}
	}

	addItem("location", "Property Location")
	addItem("rooms", "Rooms")
	addItem("renovations", "Renovations")
	addItem("amenities", "Amenities")
	addItem("dining", "Dining")
	addItem("business_amenities", "Business, Other Amenities")
	addItem("attractions", "Attractions")

	content := &hotelprovidercontent.WebsiteDescriptionHotelContent{
		FullDesc: fullDescription.String(),
	}

	if content.FullDesc == "" {
		return nil
	}

	return content
}

func (m *HotelProviderContentAction) ExtractWebContent(hotel *rapid.Hotel) *hotelprovidercontent.WebsiteHotelContent {

	content := &hotelprovidercontent.WebsiteHotelContent{}

	content.PropertyId = hotel.PropertyId
	content.Name = hotel.Name
	content.Phone = hotel.Phone

	if hotel.Address != nil {

		content.Address = &hotelprovidercontent.Address{
			City:        hotel.Address.City,
			Country:     hotel.Address.CountryCode,
			State:       hotel.Address.State,
			FullAddress: m.GenerateFullAddress(hotel),
			Line1:       hotel.Address.Line1,
			Line2:       hotel.Address.Line2,
			PostalCode:  hotel.Address.PostalCode,
		}
	}

	if hotel.Images != nil {

		for _, image := range hotel.Images {

			hotelImage := &hotelprovidercontent.HotelImage{
				Primary: image.HeroImage,
				Caption: image.Caption,
			}

			var findImage = func(postfix string) string {

				for _, link := range image.Links {

					if strings.Index(link.Href, postfix) > 0 {
						return link.Href
					}
				}

				return ""
			}

			hotelImage.SearchUrl = findImage("_b.")
			hotelImage.DetailUrl = findImage("_z.")
			hotelImage.ThumbnailUrl = findImage("_t.")

			if hotelImage.DetailUrl == "" {
				hotelImage.DetailUrl = hotelImage.SearchUrl
			}

			if hotelImage.SearchUrl == "" {
				hotelImage.SearchUrl = hotelImage.DetailUrl
			}

			if hotelImage.SearchUrl == "" {
				hotelImage.SearchUrl = hotelImage.ThumbnailUrl
				hotelImage.DetailUrl = hotelImage.ThumbnailUrl
			}

			if hotelImage.SearchUrl == "" {
				continue
			}

			content.Images = append(content.Images, hotelImage)
		}
	}

	if hotel.Location != nil && hotel.Location.Coordinates != nil {

		content.Lat = hotel.Location.Coordinates.Latitude
		content.Lon = hotel.Location.Coordinates.Longitude
	}

	if hotel.Ratings != nil && hotel.Ratings.Property != nil && hotel.Ratings.Property.Type == "Star" {

		content.StarRating, _ = strconv.ParseFloat(hotel.Ratings.Property.Rating, 64)
	}

	if hotel.Ratings != nil && hotel.Ratings.Guest != nil {

		content.GuestRating = &hotelprovidercontent.GuestRating{
			Count: hotel.Ratings.Guest.Count,
		}

		content.GuestRating.RecommendationPercent, _ = strconv.ParseFloat(hotel.Ratings.Guest.RecommendationPercent, 64)
		content.GuestRating.OverallRating, _ = strconv.ParseFloat(hotel.Ratings.Guest.Overall, 64)

		{
			rating, err := strconv.ParseFloat(hotel.Ratings.Guest.Amenities, 64)

			if err == nil {
				content.GuestRating.Items = append(content.GuestRating.Items, &hotelprovidercontent.GuestRatingItem{
					Name:   "Amenities",
					Rating: rating,
				})
			}
		}

		{
			rating, err := strconv.ParseFloat(hotel.Ratings.Guest.Cleanliness, 64)

			if err == nil {
				content.GuestRating.Items = append(content.GuestRating.Items, &hotelprovidercontent.GuestRatingItem{
					Name:   "Cleanliness",
					Rating: rating,
				})
			}
		}

		{
			rating, err := strconv.ParseFloat(hotel.Ratings.Guest.Comfort, 64)

			if err == nil {
				content.GuestRating.Items = append(content.GuestRating.Items, &hotelprovidercontent.GuestRatingItem{
					Name:   "Comfort",
					Rating: rating,
				})
			}
		}

		{
			rating, err := strconv.ParseFloat(hotel.Ratings.Guest.Condition, 64)

			if err == nil {
				content.GuestRating.Items = append(content.GuestRating.Items, &hotelprovidercontent.GuestRatingItem{
					Name:   "Condition",
					Rating: rating,
				})
			}
		}

		{
			rating, err := strconv.ParseFloat(hotel.Ratings.Guest.Neighborhood, 64)

			if err == nil {
				content.GuestRating.Items = append(content.GuestRating.Items, &hotelprovidercontent.GuestRatingItem{
					Name:   "Neighborhood",
					Rating: rating,
				})
			}
		}

		{
			rating, err := strconv.ParseFloat(hotel.Ratings.Guest.Service, 64)

			if err == nil {
				content.GuestRating.Items = append(content.GuestRating.Items, &hotelprovidercontent.GuestRatingItem{
					Name:   "Service",
					Rating: rating,
				})
			}
		}

	}

	if hotel.Amenities != nil {

		for _, amenity := range hotel.Amenities {

			content.Amenities = append(content.Amenities, &hotelprovidercontent.Amenity{
				Id:    amenity.Id,
				Name:  amenity.Name,
				Value: amenity.Value,
			})
		}
	}

	return content
}

func (m *HotelProviderContentAction) GenerateFullAddress(hotel *rapid.Hotel) string {

	fullAddressItems := []string{}

	fullAddressItems = append(fullAddressItems, hotel.Address.Line1)

	if hotel.Address.Line2 != "" {
		fullAddressItems = append(fullAddressItems, hotel.Address.Line2)
	}

	fullAddressItems = append(fullAddressItems, hotel.Address.City)

	if hotel.Address.State != "" {
		fullAddressItems = append(fullAddressItems, hotel.Address.State)
	}

	fullAddressItems = append(fullAddressItems, hotel.Address.PostalCode)
	fullAddressItems = append(fullAddressItems, hotel.Address.CountryCode)

	return strings.Join(fullAddressItems, ", ")
}

func (m *HotelProviderContentAction) ExtractImages(hotel *rapid.Hotel) *hotelprovidercontent.Images {

	images := &hotelprovidercontent.Images{}

	if hotel.Images == nil || len(hotel.Images) == 0 {
		return images
	}

	for _, image := range hotel.Images {

		img := &hotelprovidercontent.Image{
			Primary: image.HeroImage,
			Name:    image.Caption,
		}

		img.Url, img.ThumbnailUrl = m.ExtractImageUrl(image)

		if img.Url == "" {
			continue
		}

		images.Images = append(images.Images, img)

	}

	return images
}

func (m *HotelProviderContentAction) ExtractDefaultImageUrl(hotel *rapid.Hotel) (string, string) {

	if hotel.Images == nil || len(hotel.Images) == 0 {
		return "", ""
	}

	imageUrl, smallImageUrl := "", ""
	for _, image := range hotel.Images {

		if image.HeroImage {
			imageUrl, smallImageUrl = m.ExtractImageUrl(image)
			break
		}
	}

	if imageUrl == "" {

		for _, image := range hotel.Images {

			imageUrl, smallImageUrl = m.ExtractImageUrl(image)

			if imageUrl != "" {
				return imageUrl, smallImageUrl
			}
		}
	}

	return "", ""
}

func (m *HotelProviderContentAction) ExtractImageUrl(image *rapid.Image) (string, string) {

	if image.Links == nil || len(image.Links) == 0 {
		return "", ""
	}

	maxSize := 0
	minSize := math.MaxInt32
	for sizeTxt, link := range image.Links {

		if strings.ToUpper(link.Method) != "GET" {
			continue
		}

		size, err := strconv.Atoi(utils.MultiReplace(sizeTxt, "px", ""))

		if err != nil {
			continue
		}

		if size > maxSize {
			maxSize = size
		}

		if size < minSize {
			minSize = size
		}
	}

	if maxSize == 0 {
		return "", ""
	}

	if imageLink, ok := image.Links[fmt.Sprintf("%dpx", maxSize)]; ok {

		if smallImageLink, ok := image.Links[fmt.Sprintf("%dpx", minSize)]; ok {

			return imageLink.Href, smallImageLink.Href
		}
	}

	return "", ""
}
