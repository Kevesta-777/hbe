package restel

import (
	"encoding/xml"
)

const (
	RestelProviderId       int    = 7
	RestelStandardLanguage string = "en-au"
)

type BaseRestelRequest struct {
	XMLName       xml.Name `xml:"peticion"`
	ServiceNumber string   `xml:"tipo"`
	RequestDesc   string   `xml:"nombre"`
	AgencyName    string   `xml:"agencia"`
}

type BaseRestelResponse struct {
	XMLName       xml.Name `xml:"respuesta"`
	ServiceNumber string   `xml:"tipo"`
	RequestDesc   string   `xml:"nombre,omitempty"`
	AgencyName    string   `xml:"agencia,omitempty"`
}

type CountryRequest struct {
	BaseRestelRequest
	RequestDetail *SimpleRequestDetail `xml:"parametros"`
}

type ProvinceRequest struct {
	BaseRestelRequest
	RequestDetail *SimpleRequestDetail `xml:"parametros"`
}

type HotelDirectoryRequest struct {
	BaseRestelRequest
	RequestDetail *HotelDerectoryRequestDetail `xml:"parametros"`
}

type SimpleRequestDetail struct {
	Language int `xml:"idioma"`
}

type HotelDerectoryRequestDetail struct {
	ProvinceCode   string `xml:"pais"`
	AgencyUserCode string `xml:"usuario"`
	Affliation     string `xml:"afiliacion"`
	Category       int    `xml:"categoria"`
	Radius         int    `xml:"radio"`
	Language       int    `xml:"idioma"`
}

type RestelHotelCodeRequest struct {
	BaseRestelRequest            *BaseRestelRequest
	RestelHotelCodeRequestDetail *RestelHotelCodeRequestDetail `xml:"parametros"`
}

type RestelRoomTypeRequest struct {
	XMLName                     xml.Name                     `xml:"peticion"`
	ServiceNumber               string                       `xml:"tipo"`
	RestelRoomTypeRequestDetail *RestelRoomTypeRequestDetail `xml:"parametros"`
}

type RestelRoomTypeRequestDetail struct {
	HotelCode string `xml:"codhot"`
	LangCode  int    `xml:"idioma"`
}

type RestelHotelCodeRequestDetail struct {
	Province    string `xml:"provincia"`
	Affiliation string `xml:"afiliacion"`
	HighDate    string `xml:"fechaalta"`
	Low         string `xml:"baja"`
}

type HotelCodeResponse struct {
	BaseRestelResponse
	HotelCodeDetail []*HotelCodeDetail `xml:"parametros>hoteles>hotel"`
}

type HotelCodeDetail struct {
	Code       string `xml:"codigo_cobol"`
	Membership string `xml:"afiliacion"`
}

type RestelHotelInfoRequest struct {
	XMLName                      xml.Name                      `xml:"peticion"`
	ServiceNumber                string                        `xml:"tipo"`
	RestelHotelInfoRequestDetail *RestelHotelInfoRequestDetail `xml:"parametros"`
}

type RestelHotelInfoRequestDetail struct {
	HotelCode string `xml:"codigo"`
	LangCode  int    `xml:"idioma"`
}

type HotelInfoResponse struct {
	BaseRestelResponse
	HotelInfoDetail []*Hotel `xml:"parametros>hotel"`
}

type RoomTypeResponse struct {
	BaseRestelResponse
	RoomTypeDetail []*RoomType `xml:"parametros>habitaciones>habitacion"`
}

type Hotel struct {
	Country        string      `xml:"pais"`
	HotelCode      string      `xml:"codigo_hotel"`
	HotelCode2     string      `xml:"codigo"`
	Affiliation    string      `xml:"hot_afiliacion"`
	Name           string      `xml:"nombre_h"`
	HotelAddress   string      `xml:"direccion"`
	ProvinceCode   string      `xml:"codprovincia"`
	HotelProvince  string      `xml:"provincia"`
	TownCode       string      `xml:"codpoblacion"`
	HotelTown      string      `xml:"poblacion"`
	ZipCode        string      `xml:"cp"`
	DuplicateCode  string      `xml:"coddup"`
	Mail           string      `xml:"mail"`
	Web            string      `xml:"web"`
	Phone          string      `xml:"telefono"`
	Images         []string    `xml:"fotos>foto"`
	Map            string      `xml:"plano"`
	Description    string      `xml:"desc_hotel"`
	NumOfRooms     string      `xml:"num_habitaciones"`
	EstablishType  string      `xml:"tipo_establecimiento"`
	Category       string      `xml:"categoria"`
	Category2      string      `xml:"categoria2"`
	LogoImage      string      `xml:"logo_h"`
	CheckIn        string      `xml:"checkin"`
	CheckOut       string      `xml:"checkout"`
	MinChildrenAge string      `xml:"edadnindes"`
	MaxChildrenAge string      `xml:"edadninhas"`
	Currency       string      `xml:"currency"`
	Brand          string      `xml:"marca"`
	Services       []*Service  `xml:"servicios>servicio"`
	Facilities     []*Facility `xml:"servicios_habitacion>servicio_habitacion"`
	// Distances      []map[string]string `xml:"distancias>distancia"`
	// Salons         []map[string]string `xml:"salones>salon"`
	Longitude string `xml:"longitud"`
	Latitude  string `xml:"latitud"`
	CityTax   string `xml:"city_tax"`
}

type RoomType struct {
	Name       string `xml:"nombre"`
	Code       string `xml:"codigo"`
	Preference string `xml:"preferencia"`
	Adults     string `xml:"adultos"`
	Children   string `xml:"ninos"`
	NameEn     string `xml:"nombre_idi>nombre_en"`
	DescEn     string `xml:"desc_idi>desc_en"`
}

type Service struct {
	Code string `xml:"codigo_servicio"`
	Desc string `xml:"desc_serv"`
}

type Facility struct {
	Code string `xml:"codigo_servicio_hab"`
	Desc string `xml:"descripciones"`
}

type Restel_HotelCode struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Restel_HotelInfo struct {
	Id       string `json:"id"`
	Content  string `json:"content"`
	RoomType string `json:"roomType"`
}

type Restel_Hotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Restel_RoomType struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Restel_HotelDirectory7 struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Restel_HotelTown struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Restel_Country struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type Restel_Province struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type DestinationResponse struct {
	XMLName      xml.Name      `xml:"Destinations"`
	Destinations []interface{} `xml:"Destination"`
}

type AvailabilityResponse struct {
	XMLName xml.Name      `xml:"Availabilities"`
	Status  []interface{} `xml:"Status"`
}

type MealResponse struct {
	XMLName xml.Name      `xml:"Meals"`
	Meal    []interface{} `xml:"Meal"`
}

type CountryResponse struct {
	XMLName xml.Name      `xml:"Countries"`
	Country []interface{} `xml:"Country"`
}

type CityResponse struct {
	XMLName xml.Name      `xml:"Cities"`
	City    []interface{} `xml:"City"`
}

type HotelCompleteResponse struct {
	XMLName xml.Name      `xml:"Hotels"`
	Hotels  []interface{} `xml:"Hotel"`
}

type HotelResponse struct {
	XMLName    xml.Name      `xml:"HotelsList"`
	HotelsList []interface{} `xml:"Hotel"`
}
type ProcessResponse struct {
	Result string
}
