package model

type DidaMismatchReport struct {
	BookingId      string
	BookingRef     string
	Status         string
	SupplierStatus string
	Price          float32
	DidaPrice      float32
	BookingDate    string
	DidaUrl        string
}
