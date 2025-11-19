package model

type DeferBookingReport struct {
	BookingId            string
	ProviderName         string
	BookingRef           string
	AgencyName           string
	AgentName            string
	UserName             string
	Total                string
	DeferDays            string
	CancellationDeadline string
	DeferPaymentDay      string
	Currency             string
}

type DeferBookingReportV2 struct {
	BookingId            string
	ProviderName         string
	BookingRef           string
	BookingPayByDate     string
	AgencyName           string
	AgentName            string
	UserName             string
	Total                string
	DeferDays            string
	CancellationDeadline string
	DeferPaymentDay      string
	Currency             string
}
