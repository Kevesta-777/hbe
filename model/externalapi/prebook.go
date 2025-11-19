package model

type PrebookRequest struct {
	Roompack *RoompackRequest `json:"roompack"`
}

type RoompackRequest struct {
	Token    string   `json:"token"`
	TokenObj *Token   `json:"-"`
	RoomRefs []string `json:"roomRefs"`
}
type PreBookingNetPrice struct {
	Price               float32                              `json:"value"`
	Currency            string                               `json:"currency"`
	CancellationPoilicy []*ExternalApiCancellationPolicyItem `json:"cancellation_policy"`
}
type PrebookResponse struct {
	GenericResponse

	PrebookToken    string             `json:"prebook_token"`
	PrebookTokenObj *Token             `json:"-"`
	NetPrice        PreBookingNetPrice `json:"net_price"`
}
