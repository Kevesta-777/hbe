package model

import "time"

type SalesReport struct {
	Id                             int     `json:"id"`
	ProductTypeId                  int     `json:"productTypeId" gorm:"column:product_type_id"`
	ProviderId                     int     `json:"providerId" gorm:"column:provider_id"`
	AgencyId                       int     `json:"agencyId" gorm:"column:agency_id"`
	ProfileId                      int     `json:"profileId" gorm:"column:profile_id"`
	NumBookings                    int     `json:"numBookings" gorm:"column:num_bookings"`
	BookingTotalRevenue            float32 `json:"bookingTotalRevenue" gorm:"column:booking_total_revenue"`
	BookingAvgRevenue              float32 `json:"bookingAvgRevenue" gorm:"column:booking_avg_revenue"`
	BookingTotalNights             int     `json:"bookingTotalNights" gorm:"column:booking_total_nights"`
	BookingTotalCost               float32 `json:"bookingTotalCost" gorm:"column:booking_total_cost"`
	BookingTotalCommission         float32 `json:"bookingTotalCommission" gorm:"column:booking_total_commission"`
	BookingTotalCommissionPayout   float32 `json:"bookingTotalCommissionPayout" gorm:"column:booking_total_commission_payout"`
	BookingTotalCommissionPayoutRr float32 `json:"bookingTotalCommissionPayoutRr" gorm:"column:booking_total_commission_payout_rr"`
	BookingTotalCommissionRr       float32 `json:"bookingTotalCommissionRr" gorm:"column:booking_total_commission_rr"`
	BookingPointsEarned            float32 `json:"bookingPointsEarned" gorm:"column:booking_points_earned"`
	ProviderName                   string  `json:"providerName" gorm:"column:name"`
	AgencyName                     string  `json:"agencyName" gorm:"column:agency_name"`

	PaymentType        string    `json:"paymentType" gorm:"column:payment_type"`
	AffiliateProfileId int       `json:"affiliateProfileId" gorm:"column:affiliate_profile_id"`
	PaidAt             time.Time `json:"paidAt" gorm:"column:paid_at"`
	CheckIn            time.Time `json:"checkIn" gorm:"column:check_in"`
	Status             int       `json:"status" gorm:"column:status"`
}

type HotelSalesReportPage struct {
	Total            int                       `json:"total"`
	Offset           int                       `json:"offset"`
	PageSize         int                       `json:"pageSize"`
	HotelSalesReport *HotelSalesReportResponse `json:"salesReport"`
}

type HotelSalesReportSearch struct {
	QueryList *HotelSalesReportRequest `json:"queryList"`
	Limit     int                      `json:"limit"`
	Offset    int                      `json:"offset"`
}

type HotelSalesReportRequest struct {
	ProductTypeId      int       `json:"productTypeId" gorm:"column:product_type_id"`
	AgencyId           int       `json:"agencyId"`
	ProviderId         int       `json:"providerId"`
	ProfileId          int       `json:"profileId"`
	AffiliateProfileId int       `json:"affiliateProfileId"`
	PaymentType        int       `json:"paymentType"`
	DateRateType       int       `json:"dateRateType"`
	ReportType         int       `json:"reportType"`
	Status             int       `json:"status"`
	HotelNameFilter    string    `json:"hotelNameFilter"`
	DateFrom           time.Time `json:"dateFrom"`
	DateTo             time.Time `json:"dateTo"`
	StayedOnly         bool      `json:"stayedOnly"`
}

type HotelSalesReportResponse struct {
	GetHotelLists     []*GetHotelList     `json:"getHotelList"`
	MinMaxDate        *MinMaxDate         `json:"minmaxMonth"`
	BookingsPerHotels []*BookingsPerHotel `json:"bookingPerHotels"`
}

type GetHotelList struct {
	HotelId     int    `json:"hotelId" gorm:"column:hotel_id"`
	Period      string `json:"period" gorm:"column:period"`
	NumBookings int    `json:"numBookings" gorm:"column:counts"`
	HotelName   string `json:"hotelName" gorm:"column:hotelname"`
}

type MinMaxDate struct {
	MinDate string `json:"minDate" gorm:"column:min"`
	MaxDate string `json:"maxDate" gorm:"column:max"`
}

type BookingsPerHotel struct {
	HotelId      int    `json:"hotelId" gorm:"column:hotel_id"`
	HotelName    string `json:"hotelname" gorm:"column:hotelname"`
	BookingCount string `json:"bookingCount" gorm:"column:bookingcount"`
}

type SalesReportPage struct {
	Total           int            `json:"total"`
	Offset          int            `json:"offset"`
	PageSize        int            `json:"pageSize"`
	SalesReportList []*SalesReport `json:"salesReportList"`
}

type SalesReportSearch struct {
	QueryList *SalesReportRequest `json:"queryList"`
	Limit     int                 `json:"limit"`
	Offset    int                 `json:"offset"`
}

type SalesReportRequest struct {
	ProductTypeId      int       `json:"productTypeId" gorm:"column:product_type_id"`
	AgencyId           int       `json:"agencyId"`
	ProviderId         int       `json:"providerId"`
	ProfileId          int       `json:"profileId"`
	AffiliateProfileId int       `json:"affiliateProfileId"`
	PaymentType        int       `json:"paymentType"`
	Status             int       `json:"status"`
	DateFrom           time.Time `json:"dateFrom"`
	DateTo             time.Time `json:"dateTo"`
	StayedOnly         bool      `json:"stayedOnly"`
	GroupBy            string    `json:"groupBy"`
	ReportType         string    `json:"reportType"`
}

// BookingsByConditions
type BookingsByConditions struct {
	// Month
	ConfirmAUMonthBookings  int `json:"confirmAUMonthBookings"`
	DeferredAUMonthBookings int `json:"deferredAUMonthBookings"`
	HeldAUMonthBookings     int `json:"heldAUMonthBookings"`

	ConfirmUSMonthBookings  int `json:"confirmUSMonthBookings"`
	DeferredUSMonthBookings int `json:"deferredUSMonthBookings"`
	HeldUSMonthBookings     int `json:"heldUSMonthBookings"`

	ConfirmNZMonthBookings  int `json:"confirmNZMonthBookings"`
	DeferredNZMonthBookings int `json:"deferredNZMonthBookings"`
	HeldNZMonthBookings     int `json:"heldNZMonthBookings"`

	ConfirmAUMonthTransfers  int `json:"confirmAUMonthTransfers"`
	DeferredAUMonthTransfers int `json:"deferredAUMonthTransfers"`
	HeldAUMonthTransfers     int `json:"heldAUMonthTransfers"`

	ConfirmUSMonthTransfers  int `json:"confirmUSMonthTransfers"`
	DeferredUSMonthTransfers int `json:"deferredUSMonthTransfers"`
	HeldUSMonthTransfers     int `json:"heldUSMonthTransfers"`

	ConfirmNZMonthTransfers  int `json:"confirmNZMonthTransfers"`
	DeferredNZMonthTransfers int `json:"deferredNZMonthTransfers"`
	HeldNZMonthTransfers     int `json:"heldNZMonthTransfers"`

	ConfirmAUMonthAttractions  int `json:"confirmAUMonthAttractions"`
	DeferredAUMonthAttractions int `json:"deferredAUMonthAttractions"`
	HeldAUMonthAttractions     int `json:"heldAUMonthAttractions"`

	ConfirmUSMonthAttractions  int `json:"confirmUSMonthAttractions"`
	DeferredUSMonthAttractions int `json:"deferredUSMonthAttractions"`
	HeldUSMonthAttractions     int `json:"heldUSMonthAttractions"`

	ConfirmNZMonthAttractions  int `json:"confirmNZMonthAttractions"`
	DeferredNZMonthAttractions int `json:"deferredNZMonthAttractions"`
	HeldNZMonthAttractions     int `json:"heldNZMonthAttractions"`

	ConfirmAUMonthCarRentals  int `json:"confirmAUMonthCarRentals"`
	DeferredAUMonthCarRentals int `json:"deferredAUMonthCarRentals"`
	HeldAUMonthCarRentals     int `json:"heldAUMonthCarRentals"`

	ConfirmUSMonthCarRentals  int `json:"confirmUSMonthCarRentals"`
	DeferredUSMonthCarRentals int `json:"deferredUSMonthCarRentals"`
	HeldUSMonthCarRentals     int `json:"heldUSMonthCarRentals"`

	ConfirmNZMonthCarRentals  int `json:"confirmNZMonthCarRentals"`
	DeferredNZMonthCarRentals int `json:"deferredNZMonthCarRentals"`
	HeldNZMonthCarRentals     int `json:"heldNZMonthCarRentals"`

	ConfirmAUMonthMultiTour  int `json:"confirmAUMonthMultiTour"`
	DeferredAUMonthMultiTour int `json:"deferredAUMonthMultiTour"`
	HeldAUMonthMultiTour     int `json:"heldAUMonthMultiTour"`

	ConfirmUSMonthMultiTour  int `json:"confirmUSMonthMultiTour"`
	DeferredUSMonthMultiTour int `json:"deferredUSMonthMultiTour"`
	HeldUSMonthMultiTour     int `json:"heldUSMonthMultiTour"`

	ConfirmNZMonthMultiTour  int `json:"confirmNZMonthMultiTour"`
	DeferredNZMonthMultiTour int `json:"deferredNZMonthMultiTour"`
	HeldNZMonthMultiTour     int `json:"heldNZMonthMultiTour"`

	ConfirmAUMonthTotal  int `json:"confirmAUMonthTotal"`
	DeferredAUMonthTotal int `json:"deferredAUMonthTotal"`
	HeldAUMonthTotal     int `json:"heldAUMonthTotal"`

	ConfirmUSMonthTotal  int `json:"confirmUSMonthTotal"`
	DeferredUSMonthTotal int `json:"deferredUSMonthTotal"`
	HeldUSMonthTotal     int `json:"heldUSMonthTotal"`

	ConfirmNZMonthTotal  int `json:"confirmNZMonthTotal"`
	DeferredNZMonthTotal int `json:"deferredNZMonthTotal"`
	HeldNZMonthTotal     int `json:"heldNZMonthTotal"`

	// Today
	ConfirmAUTodayBookings  int `json:"confirmAUTodayBookings"`
	DeferredAUTodayBookings int `json:"deferredAUTodayBookings"`
	HeldAUTodayBookings     int `json:"heldAUTodayBookings"`

	ConfirmUSTodayBookings  int `json:"confirmUSTodayBookings"`
	DeferredUSTodayBookings int `json:"deferredUSTodayBookings"`
	HeldUSTodayBookings     int `json:"heldUSTodayBookings"`

	ConfirmNZTodayBookings  int `json:"confirmNZTodayBookings"`
	DeferredNZTodayBookings int `json:"deferredNZTodayBookings"`
	HeldNZTodayBookings     int `json:"heldNZTodayBookings"`

	ConfirmAUTodayTransfers  int `json:"confirmAUTodayTransfers"`
	DeferredAUTodayTransfers int `json:"deferredAUTodayTransfers"`
	HeldAUTodayTransfers     int `json:"heldAUTodayTransfers"`

	ConfirmUSTodayTransfers  int `json:"confirmUSTodayTransfers"`
	DeferredUSTodayTransfers int `json:"deferredUSTodayTransfers"`
	HeldUSTodayTransfers     int `json:"heldUSTodayTransfers"`

	ConfirmNZTodayTransfers  int `json:"confirmNZTodayTransfers"`
	DeferredNZTodayTransfers int `json:"deferredNZTodayTransfers"`
	HeldNZTodayTransfers     int `json:"heldNZTodayTransfers"`

	ConfirmAUTodayAttractions  int `json:"confirmAUTodayAttractions"`
	DeferredAUTodayAttractions int `json:"deferredAUTodayAttractions"`
	HeldAUTodayAttractions     int `json:"heldAUTodayAttractions"`

	ConfirmUSTodayAttractions  int `json:"confirmUSTodayAttractions"`
	DeferredUSTodayAttractions int `json:"deferredUSTodayAttractions"`
	HeldUSTodayAttractions     int `json:"heldUSTodayAttractions"`

	ConfirmNZTodayAttractions  int `json:"confirmNZTodayAttractions"`
	DeferredNZTodayAttractions int `json:"deferredNZTodayAttractions"`
	HeldNZTodayAttractions     int `json:"heldNZTodayAttractions"`

	ConfirmAUTodayCarRentals  int `json:"confirmAUTodayCarRentals"`
	DeferredAUTodayCarRentals int `json:"deferredAUTodayCarRentals"`
	HeldAUTodayCarRentals     int `json:"heldAUTodayCarRentals"`

	ConfirmUSTodayCarRentals  int `json:"confirmUSTodayCarRentals"`
	DeferredUSTodayCarRentals int `json:"deferredUSTodayCarRentals"`
	HeldUSTodayCarRentals     int `json:"heldUSTodayCarRentals"`

	ConfirmNZTodayCarRentals  int `json:"confirmNZTodayCarRentals"`
	DeferredNZTodayCarRentals int `json:"deferredNZTodayCarRentals"`
	HeldNZTodayCarRentals     int `json:"heldNZTodayCarRentals"`

	ConfirmAUTodayMultiTour  int `json:"confirmAUTodayMultiTours"`
	DeferredAUTodayMultiTour int `json:"deferredAUTodayMultiTour"`
	HeldAUTodayMultiTour     int `json:"heldAUTodayMultiTour"`

	ConfirmUSTodayMultiTour  int `json:"confirmUSTodayMultiTour"`
	DeferredUSTodayMultiTour int `json:"deferredUSTodayMultiTour"`
	HeldUSTodayMultiTour     int `json:"heldUSTodayMultiTour"`

	ConfirmNZTodayMultiTour  int `json:"confirmNZTodayMultiTour"`
	DeferredNZTodayMultiTour int `json:"deferredNZTodayMultiTour"`
	HeldNZTodayMultiTour     int `json:"heldNZTodayMultiTour"`

	ConfirmAUTodayTotal  int `json:"confirmAUTodayTotal"`
	DeferredAUTodayTotal int `json:"deferredAUTodayTotal"`
	HeldAUTodayTotal     int `json:"heldAUTodayTotal"`

	ConfirmUSTodayTotal  int `json:"confirmUSTodayTotal"`
	DeferredUSTodayTotal int `json:"deferredUSTodayTotal"`
	HeldUSTodayTotal     int `json:"heldUSTodayTotal"`

	ConfirmNZTodayTotal  int `json:"confirmNZTodayTotal"`
	DeferredNZTodayTotal int `json:"deferredNZTodayTotal"`
	HeldNZTodayTotal     int `json:"heldNZTodayTotal"`
}

// DailySalesReport
type DailySalesReport struct {
	// Today
	ConfirmAUTodayBookings  int `json:"confirmAUTodayBookings"`
	DeferredAUTodayBookings int `json:"deferredAUTodayBookings"`
	HeldAUTodayBookings     int `json:"heldAUTodayBookings"`

	ConfirmUSTodayBookings  int `json:"confirmUSTodayBookings"`
	DeferredUSTodayBookings int `json:"deferredUSTodayBookings"`
	HeldUSTodayBookings     int `json:"heldUSTodayBookings"`

	ConfirmNZTodayBookings  int `json:"confirmNZTodayBookings"`
	DeferredNZTodayBookings int `json:"deferredNZTodayBookings"`
	HeldNZTodayBookings     int `json:"heldNZTodayBookings"`

	ConfirmAUTodayTransfers  int `json:"confirmAUTodayTransfers"`
	DeferredAUTodayTransfers int `json:"deferredAUTodayTransfers"`
	HeldAUTodayTransfers     int `json:"heldAUTodayTransfers"`

	ConfirmUSTodayTransfers  int `json:"confirmUSTodayTransfers"`
	DeferredUSTodayTransfers int `json:"deferredUSTodayTransfers"`
	HeldUSTodayTransfers     int `json:"heldUSTodayTransfers"`

	ConfirmNZTodayTransfers  int `json:"confirmNZTodayTransfers"`
	DeferredNZTodayTransfers int `json:"deferredNZTodayTransfers"`
	HeldNZTodayTransfers     int `json:"heldNZTodayTransfers"`

	ConfirmAUTodayAttractions  int `json:"confirmAUTodayAttractions"`
	DeferredAUTodayAttractions int `json:"deferredAUTodayAttractions"`
	HeldAUTodayAttractions     int `json:"heldAUTodayAttractions"`

	ConfirmUSTodayAttractions  int `json:"confirmUSTodayAttractions"`
	DeferredUSTodayAttractions int `json:"deferredUSTodayAttractions"`
	HeldUSTodayAttractions     int `json:"heldUSTodayAttractions"`

	ConfirmNZTodayAttractions  int `json:"confirmNZTodayAttractions"`
	DeferredNZTodayAttractions int `json:"deferredNZTodayAttractions"`
	HeldNZTodayAttractions     int `json:"heldNZTodayAttractions"`

	ConfirmAUTodayCarRentals  int `json:"confirmAUTodayCarRentals"`
	DeferredAUTodayCarRentals int `json:"deferredAUTodayCarRentals"`
	HeldAUTodayCarRentals     int `json:"heldAUTodayCarRentals"`

	ConfirmUSTodayCarRentals  int `json:"confirmUSTodayCarRentals"`
	DeferredUSTodayCarRentals int `json:"deferredUSTodayCarRentals"`
	HeldUSTodayCarRentals     int `json:"heldUSTodayCarRentals"`

	ConfirmNZTodayCarRentals  int `json:"confirmNZTodayCarRentals"`
	DeferredNZTodayCarRentals int `json:"deferredNZTodayCarRentals"`
	HeldNZTodayCarRentals     int `json:"heldNZTodayCarRentals"`

	ConfirmAUTodayTotal  int `json:"confirmAUTodayTotal"`
	DeferredAUTodayTotal int `json:"deferredAUTodayTotal"`
	HeldAUTodayTotal     int `json:"heldAUTodayTotal"`

	ConfirmUSTodayTotal  int `json:"confirmUSTodayTotal"`
	DeferredUSTodayTotal int `json:"deferredUSTodayTotal"`
	HeldUSTodayTotal     int `json:"heldUSTodayTotal"`

	ConfirmNZTodayTotal  int `json:"confirmNZTodayTotal"`
	DeferredNZTodayTotal int `json:"deferredNZTodayTotal"`
	HeldNZTodayTotal     int `json:"heldNZTodayTotal"`

	ConfirmAUTodayMultiTour  int `json:"confirmAUTodayMultiTour"`
	DeferredAUTodayMultiTour int `json:"deferredAUTodayMultiTour"`
	HeldAUTodayMultiTour     int `json:"heldAUTodayMultiTour"`

	ConfirmUSTodayMultiTour  int `json:"confirmUSTodayMultiTour"`
	DeferredUSTodayMultiTour int `json:"deferredUSTodayMultiTour"`
	HeldUSTodayMultiTour     int `json:"heldUSTodayMultiTour"`

	ConfirmNZTodayMultiTour  int `json:"confirmNZTodayMultiTour"`
	DeferredNZTodayMultiTour int `json:"deferredNZTodayMultiTour"`
	HeldNZTodayMultiTour     int `json:"heldNZTodayMultiTour"`
}
