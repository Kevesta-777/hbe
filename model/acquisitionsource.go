package model

type AcquisitionSource struct {
	Id          int    `json:"id,omitempty"`
	Name        string `json:"name"`
	DisplayName string `json:"displayname"`
	Territory   string `json:"territory"`
}
