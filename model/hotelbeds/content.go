package hotelbeds

type Request struct {
	ContentUrl     string `json:"contentUrl"`
	From           int    `json:"from"`
	To             int    `json:"to"`
	LastUpdateTime string `json:"lastUpdateTime"`
}

type Response struct {
	From  int `json:"from"`
	To    int `json:"to"`
	Total int `json:"total"`

	AuditData *AuditData `json:"auditData"`
}

type AuditData struct {
	ProcessTime string `json:"processTime"`
	Timestamp   string `json:"timestamp"`
	RequestHost string `json:"requestHost"`
	ServerId    string `json:"serverId"`
	Environment string `json:"environment"`
	Release     string `json:"release"`
	Internal    string `json:"internal"`
}


type Context struct {

	Facilities map[string]*Facility
	RoomTypes map[string]*RoomType
}