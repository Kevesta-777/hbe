package model

type AgencyDetails struct {
	LogoLibrary *LogoLibrary `json:"logoLibrary"`
}

type LogoLibrary struct {
	Items []*LogoItem `json:"items"`
}

type LogoItem struct {
	Url string `json:"url"`
}
