package model

type RebookRequest struct {
	OriginalBookingId string `json:"originalBookingId"`
	PrebookToken      string `json:"prebookToken"`
	PrebookTokenObj   *Token `json:"-"`
}

type RebookResponse struct {
	GenericResponse

	NewId    string  `json:"newId"`
	NewNet   float32 `json:"newNet"`
	Currency string  `json:"currency"`
}
