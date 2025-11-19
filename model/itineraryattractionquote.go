package model

import (
	"roomres/model/attraction"
	attraction2 "roomres/model/attraction"
)

type RequestAttractionQuoteByGuid struct {
	Id           string `json:"id"`
	StartDate    string `json:"startDate"`
	EndDate      string `json:"endDate"`
	Adults       int    `json:"adults"`
	Children     int    `json:"children"`
	ChildrenAges []int  `json:"childrenAges"`
}

type ResponseAttractionCustomerQuota struct {
	Id          int
	UserId      int
	AgencyId    int
	BookingId   int
	PageUuid    string
	MerchPageId int

	AgencyLogo           string
	CustomerName         string
	CustomerFirstName    string
	CustomerLastName     string
	CustomerEmail        string
	CustomerMobileNumber string
	PackageName          string
	PackageDescription   string
	PackageDescription2  string
	PackageDescription3  string
	DestinationImageUrl  string
	MerchpageDetail      *MerchpageDetail
	Attractions          []*ActivitySimple
	Paxes                []*attraction.Pax
	StartDate            string
}

type RequestAttractionQuoteStep2 struct {
	Uuid          string   `json:"uuid"`
	ActivityCodes []string `json:"activityCodes"`
	StartDate     string   `json:"startDate"`
	EndDate       string   `json:"endDate"`
	Adults        int      `json:"adults"`
	Children      int      `json:"children"`
	ChildrenAges  []int    `json:"childrenAges"`
}

type ResponseAttractionQuoteStep2 struct {
	Attractions []*ActivityDetail
}

type RequestAttractionQuoteStep3 struct {
	Uuid         string `json:"uuid"`
	ActivityCode string `json:"activityCode"`
	ModalityCode string `json:"modalityCode"`
	StartDate    string `json:"startDate"`
	EndDate      string `json:"endDate"`
	Adults       int    `json:"adults"`
	Children     int    `json:"children"`
	ChildrenAges []int  `json:"childrenAges"`
}

type ResponseAttractionQuoteStep3 struct {
	Activity *ActivityDetail
	StripePk string
}

type RequestAttractionQuoteBookingConfirm struct {
	Uuid         string                `json:"uuid"`
	From         string                `json:"from"`
	To           string                `json:"to"`
	RateKey      string                `json:"rateKey"`
	Sessions     string                `json:"sessions"`
	ActivityCode string                `json:"activityCode"`
	ModalityCode string                `json:"modalityCode"`
	Paxes        []*PaxRequest         `json:"paxes"`
	Email        string                `json:"email"`
	Phone        string                `json:"phone"`
	Currency     string                `json:"currency"`
	Answers      []*attraction2.Answer `json:"answers"`

	StripeToken     string `json:"stripeToken"`
	PaymentType     string `json:"paymentType"`
	PaymentIntentId string `json:"paymentIntentId"`
	CcId            int    `json:"ccId"`

	CCType     string `json:"ccType"`
	CCNumber   string `json:"ccNumber"`
	CCName     string `json:"ccName"`
	CCExpMonth string `json:"ccExpMonth"`
	CCExpYear  string `json:"ccExpYear"`
	Cvv        string `json:"cvv"`
}

type ResponseAttractionQuoteBookingConfirm struct {
	Result *ItineraryConfirmation
}
