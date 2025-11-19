package action

import (
	"fmt"
	utils2 "roomres/action/utils"
	"roomres/constants"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
	"roomres/utils"
	"strings"
)

func (m *ItineraryAction) GenerateProviderNotes(hbeHotel *models.Hotel) string {

	uniqueNotes := []string{}

	if hbeHotel.CheckInInstructions != "" {
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Check In Instructions</h5>", hbeHotel.CheckInInstructions))
	}

	if hbeHotel.SpecialCheckInInstructions != "" {
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Special Check In Instructions</h5>", hbeHotel.SpecialCheckInInstructions))
	}

	uniqueNotesMap := map[string]int{}

	for _, room := range hbeHotel.RoomTypes {
		key := strings.ToLower(strings.Trim(room.Notes, " "))
		if _, ok := uniqueNotesMap[key]; !ok {
			uniqueNotesMap[key] = 0
			uniqueNotes = append(uniqueNotes, utils.Nl2br(strings.Trim(room.Notes, " ")))
		}
	}

	if hbeHotel.PoliciesText != "" {
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Policies</h5>", hbeHotel.PoliciesText))
	}

	if hbeHotel.RenovationsText != "" {
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Renovations</h5>", hbeHotel.RenovationsText))
	}

	if hbeHotel.FeesText != "" {
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Fees</h5>", hbeHotel.FeesText))
	}

	return strings.Join(uniqueNotes, "<br />")
}

func (m *ItineraryAction) GenerateProviderNotesNoRoomsByHotelId(hotelId int) (combinedText, fees, checkInInstructions, specialCheckInInstructions string) {

	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
		utils2.GetProviderIdForMapping(constants.RapidOta), hotelId)

	var hotelprovidercontentPolicy *hotelprovidercontent.Policy
	var hotelprovidercontentDescriptions *hotelprovidercontent.Descriptions

	if len(hotelMappings) > 0 {

		hotelprovidercontentPolicy = m.HotelProviderContentAction.GetPolicies(constants.RapidOta, hotelMappings[0].SupplierId)
		hotelprovidercontentDescriptions = m.HotelProviderContentAction.GetDescriptions(constants.RapidOta, hotelMappings[0].SupplierId)
	}

	return m.GenerateProviderNotesNoRooms(hotelprovidercontentPolicy, hotelprovidercontentDescriptions)
}

func (m *ItineraryAction) GenerateProviderNotesNoRooms(
	hotelprovidercontentPolicy *hotelprovidercontent.Policy,
	hotelprovidercontentDescriptions *hotelprovidercontent.Descriptions) (combinedText, fees, checkInInstructions, specialCheckInInstructions string) {

	uniqueNotes := []string{}

	if hotelprovidercontentPolicy != nil && hotelprovidercontentPolicy.CheckInInstructions != "" {
		checkInInstructions = hotelprovidercontentPolicy.CheckInInstructions
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Check In Instructions</h5>", hotelprovidercontentPolicy.CheckInInstructions))
	}

	if hotelprovidercontentPolicy != nil && hotelprovidercontentPolicy.SpecialCheckInInstructions != "" {
		specialCheckInInstructions = hotelprovidercontentPolicy.SpecialCheckInInstructions
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Special Check In Instructions</h5>", hotelprovidercontentPolicy.SpecialCheckInInstructions))
	}

	if hotelprovidercontentPolicy != nil && hotelprovidercontentPolicy.Policies != "" {
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Policies</h5>", hotelprovidercontentPolicy.Policies))
	}

	if hotelprovidercontentDescriptions != nil {

		var renovationDescription = hotelprovidercontentDescriptions.GetByTypeName("renovations")

		if renovationDescription != nil {
			uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Renovations</h5>", renovationDescription.Body))
		}
	}

	if hotelprovidercontentPolicy != nil && hotelprovidercontentPolicy.Fees != "" {
		fees = hotelprovidercontentPolicy.Fees
		uniqueNotes = append(uniqueNotes, fmt.Sprintf("%s%s", "<br/><h5>Fees</h5>", hotelprovidercontentPolicy.Fees))
	}

	combinedText = strings.Join(uniqueNotes, "<br />")

	return
}

/*
$notes = [
	$this->specialCheckInInstructions != '' ? '<h5>Special Check In Instructions</h5>' . $this->specialCheckInInstructions : '',
	$this->checkInInstructions != '' ? '<h5>Check In Instructions</h5>' . $this->checkInInstructions : '',
];
foreach($this->getRoomTypes() as $provider => $roomTypes) {
	foreach($roomTypes as $roomType) {
		$notes[] = nl2br(trim($roomType->RoomNotes));
	}
}
$notes = array_filter(array_unique($notes));
return implode('<br />', $notes);

*/
