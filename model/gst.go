package model

type Gst struct {
	GstType  int     `json:"gstType"`
	GstValue float32 `json:"gstValue"`
}

type GstRequest struct {
	HotelId    int `json:"hotelId"`
	ProviderId int `json:"providerId"`
}

type GstBookingRequest struct {
	BookingId int `json:"bookingId"`
}

type GstResponse struct {
	DisplayGstMessage bool   `json:"displayGstMessage"`
	GstMessage        string `json:"gstMessage"`
}
