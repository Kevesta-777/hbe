package model

type AgodaMismatchReport struct {
	BookingId      string
	BookingRef     string
	Status         string
	SupplierStatus string
	Price          float32
	AgodaPrice     float32
	BookingDate    string
	AgodaUrl       string
}
