package model

type SearchSingleHotelRequest struct {
	CheckIn     string  `json:"checkin"`
	CheckOut    string  `json:"checkout"`
	HotelId     string  `json:"hotel"`
	ShowDetails bool    `json:"show_details"`
	Rooms       []*Room `json:"rooms"`
}
type ChildAge struct {
	Age int `json:"age"`
}
type Room struct {
	Adults             int         `json:"adults"`
	Children           int         `json:"children"`
	Cots               int         `json:"cots"`
	ChildAges          []*ChildAge `json:"childages"`
	RequestedBedTypeId string      `json:"requestedBedTypeId"`
}
type ProviderNames struct {
	ProviderName []*string
}
type SearchSingleHotelResponse struct {
	GenericResponse

	Hotel     *Hotel      `json:"hotel"`
	RoomPacks []*RoomPack `json:"roompacks"`
}
type Hotel struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}

type RoomPack struct {
	Token                             string                               `json:"token"`
	TokenObj                          *Token                               `json:"tokenObj,omitempty"`
	NetPrice                          NetPrice                             `json:"net_price"`
	Supplier                          string                               `json:"supplier"`
	ExternalApiCancellationPolicyItem []*ExternalApiCancellationPolicyItem `json:"cancellation_policies,omitempty"`
	RoomPackRooms                     []*PackRooms                         `json:"rooms"`
}
type NetPrice struct {
	Price    float32 `json:"value"`
	Currency string  `json:"currency"`
}
type PackRooms struct {
	Reference int    `json:"reference"`
	Name      string `json:"name"`
	BoardType string `json:"board"`
}
