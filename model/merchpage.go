package model

import (
	"encoding/json"
	"roomres/hbemodels/models"
	"roomres/repository"
)

type MerchSearch struct {
	MerchpageId int `json:"merchpageId"`
}

type MerchPageRequest struct {
	MerchPageId    string                `json:"merchPageId"`
	LiveRates      bool                  `json:"liveRates"`
	AgencyId       int                   `json:"agencyId"`
	UserId         int                   `json:"userId"`
	CheckIn        string                `json:"checkIn"`
	CheckOut       string                `json:"checkOut"`
	RequestedRooms []*models.RoomRequest `json:"rooms"`
}

type NewMerchPageRequest struct {
	Id          int    `json:"id"`
	PageDetails string `json:"page_details"`
	PageName    string `json:"page_name"`
}

type SearchMerchHotelsRequest struct {
	SearchString string `json:"searchString"`
}

type SearchAttractionsRequest struct {
	Query string `json:"query"`
}

type MerchHotel struct {
	HotelId       int           `json:"hotelId"`
	HotelName     string        `json:"hotelName"`
	Description   string        `json:"description"`
	Images        []*HotelImage `json:"images"`
	StarRating    float32       `json:"starRating"`
	PricePerNight string        `json:"price_per_night"`
	ProviderId    int           `json:"providerId"`
}

type MerchAttraction struct {
	AttractionId    int              `json:"attractionId"`
	AttractionName  string           `json:"attractionName"`
	AttractionCode  string           `json:"attractionCode"`
	DestinationCode string           `json:"destinationCode"`
	Description     string           `json:"description"`
	Images          []*ActivityImage `json:"images"`
}
type MerchpageResponse struct {
	ContentblockAd *ContentblockAd `json:"contentBlock"`
	Items          []interface{}   `json:"items"`
}

type MerchPageDb struct {
	MerchPage   *repository.Merchpage
	PageDetails *MerchpageDetail
}

type Merchpage struct {
	Id                int    `json:"id"`
	AgencyCreatedById int    `json:"agencyCreatedById"`
	UserCreatedById   string `json:"userCreatedById"`
	//PageDetails       string            `json:"pageDetails"`
	PageName               string                 `json:"pageName"`
	Hotels                 []*MerchHotelView      `json:"hotels"`
	Attractions            []*MerchAttractionView `json:"attractions"`
	Products               []*MerchProductView    `json:"products"`
	BannerUrl              string                 `json:"bannerUrl"`
	PageUuid               string                 `json:"pageUuid"`
	PageUrl                string                 `json:"pageUrl"`
	BannerContentBlockAdId int                    `json:"bannerContentBlockAdId"`
}

type CreateMerchpageResponse struct {
	Result bool   `json:"result"`
	Url    string `json:"url"`
}

type MerchHotelView struct {
	HotelId   int    `json:"hotelId"`
	HotelName string `json:"hotelName"`
}

type MerchProductView struct {
	Id     int    `json:"id"`
	TypeId int    `json:"typeId"`
	Name   string `json:"name"`
}

type MerchAttractionView struct {
	AttractionId   int    `json:"attractionId"`
	AttractionCode string `json:"attractionCode"`
	AttractionName string `json:"attractionName"`
}

type MerchHotelViewWithAddress struct {
	HotelId      int    `json:"hotelId"`
	HotelName    string `json:"hotelName"`
	HotelAddress string `json:"hotelAddress"`
}

type SearchMerchHotelResponse struct {
	Hotels []*MerchHotelView `json:"hotels"`
}

type SearchMerchHotelWithAddressResponse struct {
	Hotels []*MerchHotelViewWithAddress `json:"hotels"`
}
type MerchpageDetail struct {
	PageConfiguratons       []*MergePageConfigurations `json:"pageConfiguratons"`
	PageConfigurationTypeId int                        `json:"pageConfigurationTypeId"`
	BannerContentBlockAdId  int                        `json:"bannerContentBlockAdId"`
}

type MergePageConfigurations struct {
	HotelIds                []int        `json:"hotelIds"`
	ProductIds              []*ProductId `json:"productIds"`
	PageConfigurationTypeId int          `json:"pageConfigurationTypeId"`
}

type ProductId struct {
	Id     int `json:"id"`
	TypeId int `json:"typeId"`
}

func NewMerchPageDb(merchpage *repository.Merchpage) (*MerchPageDb, error) {

	merchpageDetail := &MerchpageDetail{}
	err := json.Unmarshal([]byte(merchpage.PageDetails), merchpageDetail)
	if err != nil {
		return nil, err
	}
	return &MerchPageDb{
		MerchPage:   merchpage,
		PageDetails: merchpageDetail,
	}, err
}
