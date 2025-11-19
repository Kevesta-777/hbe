package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strings"
)

func (m *ItineraryAction) CloneItinerary(request *model.ItineraryCloneRequest) (*repository.Itinerary, error) {
	itinerary := m.LoadItineraryByStatus(request.ItineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
	})

	//newStartDate, _ := time.Parse(utils.LayoutYYYYMMDD, request.StartDate)
	//oldStartDate := itinerary.FirstCheckIn.Time
	//diffDate := newStartDate.Sub(oldStartDate)

	itinerary.Id = 0
	itinerary.OriginalItineraryId.Valid = true
	itinerary.OriginalItineraryId.Int64 = int64(request.ItineraryId)
	itinerary.UserId = m.Context.User.Id
	itinerary.AgencyId = m.Context.Agency.Id
	itinerary.ProfileId = m.Context.Profile.Id
	itinerary.TemplateAccessType = 0
	itinerary.TemplateAccessDetail.Valid = false

	itinerary.ActionId = ""

	itinerary.Code = ""
	itinerary.Status = 0
	itinerary.HoldAt = utils.NullTime{Valid: false}

	itinerary.PaidAt = utils.NullTime{Valid: false}
	itinerary.PaymentRef = ""

	m.BookingItineraryRepository.Save(itinerary)

	firstName := ""
	lastName := ""

	if request.Bookings != nil && len(request.Bookings) > 0 {
		firstName = request.Bookings[0].Rooms[0].Guests[0].FirstName
		lastName = request.Bookings[0].Rooms[0].Guests[0].LastName
	} else if request.Transfers != nil && len(request.Transfers) > 0 {
		firstName = request.Transfers[0].Guests[0].FirstName
		lastName = request.Transfers[0].Guests[0].LastName
	} else if request.Attractions != nil && len(request.Attractions) > 0 {
		firstName = request.Attractions[0].AttractionToClone.Paxes[0].FirstName
		lastName = request.Attractions[0].AttractionToClone.Paxes[0].LastName
	}

	itinerary.Code = fmt.Sprintf("%s%d",
		strings.ToUpper(firstName[0:1])+strings.ToUpper(lastName[0:1]),
		itinerary.Id)

	itinerary.Name = fmt.Sprintf("%s %s", firstName, lastName)

	m.BookingItineraryRepository.Save(itinerary)

	if !m.CloneItineraryHotels(itinerary, request, firstName, lastName) {
		return nil, nil
	}

	if !m.CloneItineraryTransfers(itinerary, request) {
		return nil, nil
	}

	if !m.CloneItineraryAttractions(itinerary, request) {
		return nil, nil
	}

	m.RefreshItineraryByItineraryId(itinerary.Id)
	m.RecalculateItineraryById(itinerary.Id)

	return itinerary, nil
}
