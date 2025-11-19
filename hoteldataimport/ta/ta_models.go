package ta

import (
	"encoding/xml"
)

type BaseTeamAmericaRequest struct {
	UserName string `xml:"xsd:UserName"`
	Password string `xml:"xsd:Password"`
}

type SoapHeader struct {
}
type SoapBody struct {
	BodyData interface{}
}

type TeamAmericaRequest struct {
	XMLName    xml.Name    `xml:"soapenv:Envelope"`
	SoapEnv    string      `xml:"xmlns:soapenv,attr"`
	Xsd        string      `xml:"xmlns:xsd,attr"`
	SoapHeader *SoapHeader `xml:"soapenv:Header"`
	SoapBody   *SoapBody   `xml:"soapenv:Body"`
}

// Model definition for ListCities
type TeamListCitiesRequest struct {
	XMLName xml.Name `xml:"xsd:ListCities"`
	BaseTeamAmericaRequest
}

type ListCitiesResponse struct {
	XMLName  xml.Name                `xml:"Envelope"`
	SoapBody *TeamListCitiesResponse `xml:"Body>ListCitiesResponse"`
}

type TeamListCitiesResponse struct {
	XMLName      xml.Name      `xml:"ListCitiesResponse"`
	CityResponse *CityResponse `xml:"cityResp"`
}

type CityResponse struct {
	CityDatas []*CityData `xml:"body"`
}

type CityData struct {
	CityCode    string `xml:"CityCode"`
	CityName    string `xml:"CityName"`
	Country     string `xml:"Country"`
	ProductDate string `xml:"ProductDate"`
}

// Model definition for ListVendors
type TeamListVendorRequest struct {
	XMLName xml.Name `xml:"xsd:ListVendor"`
	BaseTeamAmericaRequest
	CityCode string `xml:"xsd:CityCode"`
	Type     string `xml:"xsd:Type"`
}

type ListVendorResponse struct {
	XMLName  xml.Name                `xml:"Envelope"`
	SoapBody *TeamListVendorResponse `xml:"Body>ListVendorResponse"`
}

type TeamListVendorResponse struct {
	XMLName        xml.Name        `xml:"ListVendorResponse"`
	VendorResponse *VendorResponse `xml:"vendorResponse"`
}

type VendorResponse struct {
	VendorDatas []*VendorData `xml:"body"`
}

type VendorData struct {
	VendorID   string `xml:"VendorID"`
	VendorName string `xml:"VendorName"`
	City       string `xml:"City"`
}

type TeamProductInfoRequest struct {
	XMLName xml.Name `xml:"xsd:ProductInfov2"`
	BaseTeamAmericaRequest
	VendorID string `xml:"xsd:VendorID"`
}

// Model definition for ListMealPlan
type TeamListMealPlanRequest struct {
	XMLName xml.Name `xml:"xsd:ListMealPlan"`
	BaseTeamAmericaRequest
}

type ProductInfoResponse struct {
	XMLName     xml.Name       `xml:"Envelope"`
	ProductInfo []*ProductInfo `xml:"Body>ProductInfov2Response>response>body"`
}

type ListMealPlanResponse struct {
	XMLName  xml.Name                  `xml:"Envelope"`
	SoapBody *TeamListMealPlanResponse `xml:"Body>ListMealPlanResponse"`
}

type TeamListMealPlanResponse struct {
	XMLName          xml.Name          `xml:"ListMealPlanResponse"`
	MealPlanResponse *MealPlanResponse `xml:"mealPlanResponse"`
}

type MealPlanResponse struct {
	MealPlanDatas []*MealPlanData `xml:"body"`
}

type ProductInfo struct {
	ProductCode       string           `xml:"ProductCode"`
	ProductType       string           `xml:"ProductType"`
	ProductName       string           `xml:"ProductName"`
	VendorName        string           `xml:"VendorName"`
	TeamVendorID      string           `xml:"TeamVendorID"`
	CityName          string           `xml:"CityName"`
	FamilyPlan        string           `xml:"FamilyPlan"`
	ChildAge          int              `xml:"ChildAge"`
	MaximumOccupancy  int              `xml:"MaximumOccupancy"`
	HotelRating       int              `xml:"HotelRating"`
	Latitude          string           `xml:"Latitude"`
	Longitude         string           `xml:"Longitude"`
	VendorImage       string           `xml:"VendorImage"`
	VendorDescription string           `xml:"VendorDescription"`
	VendorAddress1    string           `xml:"VendorAddress1"`
	VendorAddress2    string           `xml:"VendorAddress2"`
	VendorState       string           `xml:"VendorState"`
	VendorCity        string           `xml:"VendorCity"`
	MealPlan          string           `xml:"MealPlan"`
	MealPlanID        string           `xml:"MealPlanID"`
	RoomType          string           `xml:"RoomType"`
	NorthStarCode     string           `xml:"NorthStarCode"`
	PropertyImage     []*PropertyImage `xml:"PropertyImage"`
	ProductDetails    string           `xml:"ProductDetail"`
	PermRoomCode      string           `xml:"PermRoomCode"`
	ResortFee         float64          `xml:"ResortFee"`
	ResortFeeType     string           `xml:"ResortFeeType"`
	NonRefundable     int              `xml:"NonRefundable"`
	VendorCountryISO  string           `xml:"VendorCountryISO"`
	VendorZip         string           `xml:"VendorZip"`
}

type PropertyImage struct {
	VendorID   string `xml:"VendorID"`
	Caption    string `xml:"Caption"`
	Thumbnail  string `xml:"Thumbnail"`
	ActualSize string `xml:"ActualSize"`
}

type MealPlanData struct {
	MealPlanId  string `xml:"MealPlanId"`
	MealPlan    string `xml:"MealPlan"`
	DateUpdated string `xml:"DateUpdated"`
	Deleted     string `xml:"Deleted"`
}

// Model definition for ListMealType
type TeamListMealTypeRequest struct {
	XMLName xml.Name `xml:"xsd:ListRoomType"`
	BaseTeamAmericaRequest
}

type ListMealTypeResponse struct {
	XMLName  xml.Name                  `xml:"Envelope"`
	SoapBody *TeamListMealTypeResponse `xml:"Body>ListRoomTypeResponse"`
}

type TeamListMealTypeResponse struct {
	XMLName          xml.Name          `xml:"ListRoomTypeResponse"`
	MealTypeResponse *MealTypeResponse `xml:"roomTypeResponse"`
}

type MealTypeResponse struct {
	MealTypeDatas []*MealTypeData `xml:"body"`
}

type MealTypeData struct {
	RoomTypeId  string `xml:"RoomTypeId"`
	RoomType    string `xml:"RoomType"`
	DateUpdated string `xml:"DateUpdated"`
	Deleted     string `xml:"Deleted"`
}

// Model definition for DB store
type TA_City struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
type TA_Vendor struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type TA_MealPlan struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type TA_MealType struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}

type TA_Hotel struct {
	Id      string `json:"id"`
	Content string `json:"content"`
}
