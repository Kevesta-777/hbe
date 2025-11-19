package hoteldo

import (
	"roomres/hbemodels/models"
)

type HotelDoSettings struct {
	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	SearchEndPoint              string `json:"SearchEndPoint"`
	BookingEndPoint             string `json:"BookingConfirmationEndPoint"`
	BookingCancelEndPoint       string `json:"BookingCancellationEndPoint"`
	PropertyDetailsEndpoint     string `json:"PropertyDetailsEndpoint"`
	GetBookingsByDateEndpoint   string `json:"GetBookingsByDateEndpoint"`
	GetItineraryEndpoint        string `json:"GetItineraryEndpoint"`
	GetHotelInformationEndpoint string `json:"GetHotelInformationEndpoint"`

	AffiliateID string `json:"AffiliateID"`
	SecretKey   string `json:"SecretKey"`

	ProfileCurrency string `json:"ProfileCurrency"`
	ProfileCountry  string `json:"ProfileCountry"`

	CreditCard *models.CreditCardInfo `json:"CreditCard"`

	//"CreditCard": {"CardType": "VISA",  "Number": "4242424242424242", "ExpiryDate": "20201020", "Cvc": "123", "HolderName": "LiXing"}
}
