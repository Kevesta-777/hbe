package model

type TransferCloneBookingInfo struct {
	OriginalBookngId int    `json:"originalBookngId"`
	PickUptime       string `json:"pickUptime"`

	Flight        *FlightLocation        `json:"flight,omitempty"`
	Accommodation *AccommodationLocation `json:"accommodation,omitempty"`
	Cruise        *CruiseLocation        `json:"cruise,omitempty"`

	// LeadPassenger    *ContactInfo        `json:"leadPassenger"`
	TransferInfo *TransferSimpleInfo `json:"transferInfo"`
}

type TransferSimpleInfo struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Adults   int    `json:"adults"`
	Children int    `json:"children"`
	Infants  int    `json:"infants"`
}
