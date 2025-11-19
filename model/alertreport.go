package model

// AlertReport
type AlertReport struct {
	BookingsInNewToday               int `json:"bookingsInNewToday"`
	BookingsWithNoPaidDate           int `json:"bookingsWithNoPaidDate"`
	HeldBookingsFailingToCancel      int `json:"heldBookingsFailingToCancel"`
	DeferredBookingsPastPaymentDate  int `json:"deferredBookingsPastPaymentDate"`
	AgodaMismatchBookingsToday       int `json:"agodaMismatchBookingsToday"`
	DuplicateBookingsToCheck         int `json:"duplicateBookingsToCheck"`
	Stripe200IssueTobeFixed          int `json:"stripe200IssueTobeFixed"`
	SupplierTimeoutIssueLevel        int `json:"supplierTimeoutIssueLevel"`
	HasTheCancelEngineRunToday       int `json:"hasTheCancelEngineRunToday"`
	CustomisableQuotesNewDatesFailed int `json:"customisableQuotesNewDatesFailed"`
	MappingErrorsSentByVervotech     int `json:"mappingErrorsSentByVervotech"`
	BookingsThatFailed               int `json:"bookingsThatFailed"`
}
