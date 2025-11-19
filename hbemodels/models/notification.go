package models

type Event struct {
	EventId              string `json:"event_id"`
	EventType            string `json:"event_type"`
	EventTime            string `json:"event_time"`
	ItineraryId          string `json:"itinerary_id"`
	Email                string `json:"email"`
	Message              string `json:"message"`
	AffiliateReferenceId string `json:"affiliate_reference_id"`
}

type EventRoom struct {
	ConfirmationId *EventRoomConfirmationId `json:"confirmation_id"`
}

type EventRoomConfirmationId struct {
	Expedia  string `json:"expedia"`
	Property string `json:"property"`
}
