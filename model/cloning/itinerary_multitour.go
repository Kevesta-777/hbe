package cloning

import (
	"roomres/bokun"
	"roomres/repository"
)

type MultiTourBooking struct {
	repository.Booking

	MultiTourToClone *MultiTourToClone `json:"multiTourToClone"`
}

type MultiTourToClone struct {
	Title           string `json:"title"`
	DurationText    string `json:"durationText"`
	DifficultyLevel string `json:"difficultyLevel"`
	PrivateActivity bool   `json:"privateActivity"`
	Excerpt         string `json:"excerpt"`

	Description  string `json:"description"`
	Included     string `json:"included"`
	Excluded     string `json:"excluded"`
	Attention    string `json:"attention"`
	Requirements string `json:"requirements"`

	BookingAnswers *bokun.BookingAnswersDto `json:"bookingAnswers"`
}
