package model

type ClarifiPropertyMapping struct {
	ClarifiId         int     `json:"clarifiId" gorm:"column:ClarifiId"`
	SupplierId        string  `json:"supplierId" gorm:"column:SupplierId"`
	ProviderId        int     `json:"providerId" gorm:"column:ProviderId"`
	HotelName         string  `json:"homename" gorm:"column:HotelName"`
	Address1          string  `json:"address1" gorm:"column:Address1"`
	Address2          string  `json:"address2" gorm:"column:Address2"`
	CityName          string  `json:"cityName" gorm:"column:CityName"`
	StateCode         string  `json:"stateCode" gorm:"column:StateCode"`
	CountryCode       string  `json:"countryCode" gorm:"column:CountryCode"`
	ZipCode           string  `json:"zipCode" gorm:"column:ZipCode"`
	Latitude          float64 `json:"latitude" gorm:"column:Latitude"`
	Longitude         float64 `json:"longitude" gorm:"column:Longitude"`
	StarRating        float64 `json:"starRating" gorm:"column:StarRating"`
	PhoneNumber       string  `json:"phoneNumber" gorm:"column:PhoneNumber"`
	FaxNumber         string  `json:"faxNumber" gorm:"column:FaxNumber"`
	Website           string  `json:"website" gorm:"column:Website"`
	MondayCheckIn     string  `json:"mondayCheckIn" gorm:"column:MondayCheckIn"`
	TuesdayCheckIn    string  `json:"tuesdayCheckIn" gorm:"column:TuesdayCheckIn"`
	WednesdayCheckIn  string  `json:"wednesdayCheckIn" gorm:"column:WednesdayCheckIn"`
	ThursdayCheckIn   string  `json:"thursdayCheckIn" gorm:"column:ThursdayCheckIn"`
	FridayCheckIn     string  `json:"fridayCheckIn" gorm:"column:FridayCheckIn"`
	SaturdayCheckIn   string  `json:"saturdayCheckIn" gorm:"column:SaturdayCheckIn"`
	SundayCheckIn     string  `json:"sundayCheckIn" gorm:"column:SundayCheckIn"`
	MondayCheckOut    string  `json:"mondayCheckOut" gorm:"column:MondayCheckOut"`
	TuesdayCheckOut   string  `json:"tuesdayCheckOut" gorm:"column:TuesdayCheckOut"`
	WednesdayCheckOut string  `json:"wednesdayCheckOut" gorm:"column:WednesdayCheckOut"`
	ThursdayCheckOut  string  `json:"thursdayCheckOut" gorm:"column:ThursdayCheckOut"`
	FridayCheckOut    string  `json:"fridayCheckOut" gorm:"column:FridayCheckOut"`
	SaturdayCheckOut  string  `json:"saturdayCheckOut" gorm:"column:SaturdayCheckOut"`
	SundayCheckOut    string  `json:"sundayCheckOut" gorm:"column:SundayCheckOut"`
	Enabled           bool    `json:"enabled" gorm:"column:IsEnabled"`
	LanguageCode      string  `json:"languageCode" gorm:"column:LanguageCode"`
	DestinationCode   string  `json:"destinationCode" gorm:"column:DestinationCode"`
	CityCode          string  `json:"cityCode" gorm:"column:CityCode"`
	ChainCode         string  `json:"chainCode" gorm:"column:ChainCode"`
	PropertyType      string  `json:"propertyType" gorm:"column:PropertyType"`
	ChainName         string  `json:"chainName" gorm:"column:ChainName"`
}

func (ClarifiPropertyMapping) TableName() string {
	return "clarifi_propertymapping"
}
