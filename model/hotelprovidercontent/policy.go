package hotelprovidercontent

// policy
type Policy struct {
	CombinedNotes string `json:"cn"`

	CheckInInstructions        string `json:"cii"`
	SpecialCheckInInstructions string `json:"scii"`
	Policies                   string `json:"p"`
	Fees                       string `json:"f"`
}
