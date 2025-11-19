package getaroom

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type GetaroomAction struct {
	Context                        *rrcontext.Context
	HbeClient                      *hbemodels.HbeClient
	DsRoomRepository               repository.IDsRoomRepository
	DsHotelRepository              repository.IDsHotelRepository
	BookingRepository              repository.IBookingRepository
	DsAvailabilityRepository       repository.IDsAvailabilityRepository
	DsSoldRepository               repository.IDsSoldRepository
	DsRateRepository               repository.IDsRateRepository
	HotelProviderContentRepository repository.IHotelProviderContentRepository
	Log                            utils.ILog
}

// our struct which contains the complete
// array of all Users in the file

type UrlObj struct {
	Large   string `json:"large"`
	Default string `json:"default"`
	Thumb   string `json:"thumb"`
}
type RawRoom struct {
	Id   string  `json:"id"`
	Urls *UrlObj `json:"urls"`
}

func NewGetaroomAction(context *rrcontext.Context) *GetaroomAction {

	return &GetaroomAction{
		Context:                        context,
		HbeClient:                      hbemodels.NewHbeClientWithDefaults(context),
		DsRoomRepository:               context.RepositoryFactory.CreateDsRoomRepository(),
		DsRateRepository:               context.RepositoryFactory.CreateDsRateRepository(),
		BookingRepository:              context.RepositoryFactory.CreateBookingRepository(),
		DsAvailabilityRepository:       context.RepositoryFactory.CreateDsAvailabilityRepository(),
		DsHotelRepository:              context.RepositoryFactory.CreateDsHotelRepository(),
		DsSoldRepository:               context.RepositoryFactory.CreateDsSoldRepository(),
		HotelProviderContentRepository: context.RepositoryFactory.CreateHotelProviderContentRepository(),
	}
}

var rawJson = `{
	"id": "04992aab-27de-535f-b872-6228f2fa8614",
	"name": {
		"en": "Standard"
	},
	"square_footage": 269,
	"max_occupancy": 4,
	"max_adults": 4,
	"max_children": 3,
	"urls":{
		"large":"http://images.getaroom-cdn.com/image/upload/s--vFWeG1Sh--/c_limit,e_improve,fl_lossy.immutable_cache,h_940,q_auto:good,w_940/v1622958167/5734febb7207cb2709c30fa8ffa1af4d209cef2c?atc=894d171a",
		"default":"http://images.getaroom-cdn.com/image/upload/s--W7UJWCzi--/c_limit,e_improve,fl_lossy.immutable_cache,h_460,q_auto:good,w_460/v1622958167/5734febb7207cb2709c30fa8ffa1af4d209cef2c?atc=894d171a",
		"thumb": "http://images.getaroom-cdn.com/image/upload/s--rXVC3U4s--/c_thumb,e_improve,fl_lossy.immutable_cache,g_custom,h_64,q_auto:good,w_64/v1622958167/5734febb7207cb2709c30fa8ffa1af4d209cef2c?atc=894d171a"
	}
}`

func (m *GetaroomAction) LoadRoom() {

	var rawRoom RawRoom
	error := json.Unmarshal([]byte(rawJson), &rawRoom)
	fmt.Println("room json parse error:", error)

	room := &hotelprovidercontent.Room{}
	image := &hotelprovidercontent.RoomImage{}

	defaultRoomImageUrl := &hotelprovidercontent.RoomImageUrl{
		ImageUrl: rawRoom.Urls.Default,
	}
	image.Urls = append(image.Urls, defaultRoomImageUrl)

	largeRoomImageUrl := &hotelprovidercontent.RoomImageUrl{
		ImageUrl: rawRoom.Urls.Large,
	}
	image.Urls = append(image.Urls, largeRoomImageUrl)

	thumbImageUrl := &hotelprovidercontent.RoomImageUrl{
		ImageUrl: rawRoom.Urls.Thumb,
	}
	image.Urls = append(image.Urls, thumbImageUrl)

	room.Images = append(room.Images, image)

}
