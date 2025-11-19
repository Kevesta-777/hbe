package cloning

import (
	"roomres/repository"
)

type CarRentalBooking struct {
	repository.Booking

	CarRentalToClone *CarRentalToClone `json:"carRentalToClone"`
}

type CarRentalToClone struct {
	Name         string `json:"name"`
	FromLocation string `json:"fromLocation"`
	ToLocation   string `json:"toLocation"`
	PickupTime   string `json:"pickupTime"`
	DropoffTime  string `json:"dropoffTime"`

	Firstname         string              `json:"firstname"`
	Lastname          string              `json:"lastname"`
	Email             string              `json:"email"`
	Phone             string              `json:"phone"`
	Birthdate         string              `json:"birthdate"`
	Street            string              `json:"street"`
	Address           string              `json:"address"`
	City              string              `json:"city"`
	PostalCode        string              `json:"postalCode"`
	StateCode         string              `json:"stateCode"`
	Country           string              `json:"country"`
	Firstname2        string              `json:"firstname2"`
	Lastname2         string              `json:"lastname2"`
	Birthdate2        string              `json:"birthdate2"`
	HasAdditional     bool                `json:"hasAdditional"`
	SpecialEquipPrefs []*SpecialEquipPref `json:"specialEquipPrefs"`
}

type SpecialEquipPref struct {
	EquipType int    `json:"equipType"`
	Quantity  int    `json:"quantity"`
	Item      string `json:"item"`
}
