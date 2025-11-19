package carrental

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	model "roomres/model"
	"roomres/model/carrental"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sort"
	"strings"

	roomresutils "roomres/utils"

	. "github.com/ahmetb/go-linq"
)

type CarRentalClient struct {
	Settings              *CarRentalSettings
	CommissionProvider    models.ICommissionProvider
	RepositoryFactory     *repository.RepositoryFactory
	ProviderlogRepository repository.IProviderlogRepository

	Log roomresutils.ILog
}

type CarRentalSettings struct {
	UserName      string `json:"UserName"`
	Password      string `json:"Password"`
	LangCountry   string `json:"LangCountry"`
	Currency      string `json:"Currency"`
	SourceCountry string `json:"SourceCountry"`

	BaseEndPoint string `json:"BaseEndPoint"`

	SearchAction              string `json:"SearchAction"`
	RateAction                string `json:"RateAction"`
	ReservationAction         string `json:"ReservationAction"`
	RetrieveReservationAction string `json:"RetrieveReservationAction"`
	CancelAction              string `json:"CancelAction"`

	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`
}

type CarRentalSettingsData struct {
	Settings *CarRentalSettings `json:"Settings"`
}

func NewCarRentalBookingProvider(context *rrcontext.Context) *CarRentalClient {

	carrentalSettings := context.Profile.GetVariableValueOrEmpty(repository.CarRentalSettingsEnum)

	c := NewCarRentalBookingProviderByDbProfile(carrentalSettings, context.Log)

	c.RepositoryFactory = context.RepositoryFactory
	c.ProviderlogRepository = c.RepositoryFactory.CreateProviderlogRepository()

	return c
}

func NewCarRentalBookingProvider_old(carrentalProviderSettings *models.CarRentalProviderSettings, log roomresutils.ILog) *CarRentalClient {

	settings := &CarRentalSettings{}

	err := json.Unmarshal([]byte(carrentalProviderSettings.Metadata), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s", carrentalProviderSettings.Metadata)
	}

	client := &CarRentalClient{
		Settings:           settings,
		CommissionProvider: carrentalProviderSettings.CommissionProvider,
		RepositoryFactory:  carrentalProviderSettings.RepositoryFactory,

		Log: log,
	}

	return client
}

func NewCarRentalBookingProviderByDbProfile(settingStr string, log roomresutils.ILog) *CarRentalClient {

	settings := &CarRentalSettingsData{}

	err := json.Unmarshal([]byte(settingStr), &settings)
	if err != nil {
		fmt.Printf("Error : settings : %s", settingStr)
	}

	client := &CarRentalClient{
		Settings: settings.Settings,

		Log: log,
	}

	return client
}

func (m *CarRentalClient) GetProviderName() string {
	return "CarRental"
}

func (m *CarRentalClient) CreateHttpHeaders(action string) map[string]string {
	return map[string]string{
		"Content-Type":    "text/xml; charset=utf-8",
		"Accept-Encoding": "gzip",
		"SOAPAction":      action,
	}
}

func (m *CarRentalClient) SearchRequest(carrentalSearchRequest *model.CarRentalSearchRequest) *model.CarRentalSearchResponse {

	searchRequest := &carrental.CarRentalSearchRequest{
		VehAvailRQCore: &carrental.VehAvailRQCore{
			RateQueryType:          "Live",
			RateQueryParameterType: 6,
			VehRentalCore: &carrental.VehRentalCore{
				PickUpDateTime: carrentalSearchRequest.StartDate,
				ReturnDateTime: carrentalSearchRequest.EndDate,
				PickUpLocation: &carrental.PickUpLocation{
					LocationCode: carrentalSearchRequest.FromGeo,
					CodeContext:  "3",
				},
				ReturnLocation: &carrental.ReturnLocation{
					LocationCode: carrentalSearchRequest.ToGeo,
					CodeContext:  "3",
				},
			},
		},
	}

	if carrentalSearchRequest.VehicleClassSize > 0 {
		searchRequest.VehAvailRQCore.VehPrefs = &carrental.VehPrefs{
			VehPref: []*carrental.VehPref{
				{
					VehClass: &carrental.VehClass{
						Size: carrentalSearchRequest.VehicleClassSize,
					},
				},
			},
		}
	}

	if carrentalSearchRequest.VendorPrefCode != "" {
		searchRequest.VehAvailRQCore.VendorPrefs = &carrental.VendorPrefs{
			VendorPref: []*carrental.VendorPref{
				{
					Code: carrentalSearchRequest.VendorPrefCode,
				},
			},
		}
	}

	if carrentalSearchRequest.DriverAge > 0 {
		searchRequest.VehAvailRQCore.DriverType = &carrental.DriverType{
			Age: carrentalSearchRequest.DriverAge,
		}
	}

	response := m.Search(searchRequest, carrentalSearchRequest.DriverCountry)

	searchResult := &model.CarRentalSearchResult{}
	m.MappingSearchResponse(response, searchResult)

	return &model.CarRentalSearchResponse{
		Result: searchResult,
	}
}

func (m *CarRentalClient) SearchRequestByLocationCode(carrentalSearchRequest *model.CarRentalSearchRequest) *model.CarRentalSearchResponse {

	searchRequest := &carrental.CarRentalSearchRequest{
		VehAvailRQCore: &carrental.VehAvailRQCore{
			RateQueryType:          "Live",
			RateQueryParameterType: 1,
			VehRentalCore: &carrental.VehRentalCore{
				PickUpDateTime: carrentalSearchRequest.StartDate,
				ReturnDateTime: carrentalSearchRequest.EndDate,
				PickUpLocation: &carrental.PickUpLocation{
					LocationCode: carrentalSearchRequest.FromLocationCode,
					CodeContext:  "1",
				},
				ReturnLocation: &carrental.ReturnLocation{
					LocationCode: carrentalSearchRequest.ToLocationCode,
					CodeContext:  "1",
				},
			},
		},
	}

	if carrentalSearchRequest.VehicleClassSize > 0 {
		searchRequest.VehAvailRQCore.VehPrefs = &carrental.VehPrefs{
			VehPref: []*carrental.VehPref{
				{
					VehClass: &carrental.VehClass{
						Size: carrentalSearchRequest.VehicleClassSize,
					},
				},
			},
		}
	}

	if carrentalSearchRequest.VendorPrefCode != "" {
		searchRequest.VehAvailRQCore.VendorPrefs = &carrental.VendorPrefs{
			VendorPref: []*carrental.VendorPref{
				{
					Code: carrentalSearchRequest.VendorPrefCode,
				},
			},
		}
	}

	if carrentalSearchRequest.DriverAge > 0 {
		searchRequest.VehAvailRQCore.DriverType = &carrental.DriverType{
			Age: carrentalSearchRequest.DriverAge,
		}
	}

	response := m.Search(searchRequest, carrentalSearchRequest.DriverCountry)

	searchResult := &model.CarRentalSearchResult{}
	m.MappingSearchResponse(response, searchResult)

	return &model.CarRentalSearchResponse{
		Result: searchResult,
	}
}

func (m *CarRentalClient) SearchRequestWithContext(carrentalSearchRequest *model.CarRentalSearchRequestWithContext) *model.CarRentalSearchResponse {

	searchRequest := &carrental.CarRentalSearchRequest{
		VehAvailRQCore: &carrental.VehAvailRQCore{
			RateQueryType:          "Live",
			RateQueryParameterType: 6,
			VehRentalCore: &carrental.VehRentalCore{
				PickUpDateTime: carrentalSearchRequest.StartDate,
				ReturnDateTime: carrentalSearchRequest.EndDate,
				PickUpLocation: &carrental.PickUpLocation{
					LocationCode: carrentalSearchRequest.FromCode,
					CodeContext:  carrentalSearchRequest.FromCodeContext,
				},
				ReturnLocation: &carrental.ReturnLocation{
					LocationCode: carrentalSearchRequest.ToCode,
					CodeContext:  carrentalSearchRequest.ToCodeContext,
				},
			},
		},
	}

	if carrentalSearchRequest.DriverAge > 0 {
		searchRequest.VehAvailRQCore.DriverType = &carrental.DriverType{
			Age: carrentalSearchRequest.DriverAge,
		}
	}

	response := m.Search(searchRequest, carrentalSearchRequest.DriverCountry)

	searchResult := &model.CarRentalSearchResult{}
	m.MappingSearchResponse(response, searchResult)

	return &model.CarRentalSearchResponse{
		Result: searchResult,
	}
}

func (m *CarRentalClient) RateRuleFromContext(request *model.CarRentalRateRuleRequest) *model.CarRentalRateRuleResponse {
	searchRequest := &carrental.CarRentalRateRuleRequest{
		Reference: &carrental.Reference{
			ID_Context: request.IdContext,
			Type:       "16",
		},
	}

	response := m.GetRateRule(searchRequest)

	result := &model.CarRentalRateRuleResult{}
	m.MappingRateRuleResponse(response, result)

	return &model.CarRentalRateRuleResponse{
		Result: result,
	}
}

func (m *CarRentalClient) RateRule(request *model.CarRentalRateSearchRequest) (*model.CarRentalRateRuleResponse, string) {
	searchResponse := m.SearchRequestByLocationCode(&model.CarRentalSearchRequest{
		StartDate: request.StartDate,
		EndDate:   request.EndDate,

		FromLocationCode: request.FromLocationCode,
		ToLocationCode:   request.ToLocationCode,

		DriverAge:        request.DriverAge,
		DriverCountry:    request.DriverCountry,
		VehicleClassSize: request.VehicleClassSize,
		VendorPrefCode:   request.VendorPrefCode,
	})

	if searchResponse.Result == nil || searchResponse.Result.Quantity == 0 {
		return nil, ""
	}

	avails := []*carrental.VehAvail{}

	//filter from search response
	From(searchResponse.Result.VehAvails).Where(func(i interface{}) bool {
		avail := i.(*carrental.VehAvail)
		vendorCarType := avail.VehAvailCore.Vehicle.VendorCarType
		vendorRateId := avail.VehAvailCore.RentalRate.RateQualifier.VendorRateID
		if vendorCarType == request.VendorCarType && vendorRateId == request.VendorRateID && request.ExcessHash == m.GetExcessHash(avail.VehAvailCore.RentalRate.VehicleCharges.VehicleCharge, avail.VehAvailInfo.PricedCoverages) {
			return true
		}
		return false
	}).ToSlice(&avails)

	fmt.Println("******** FOUND matched result", len(avails), len(searchResponse.Result.VehAvails))

	if len(avails) == 0 {
		return nil, ""
	}

	idContext := avails[len(avails)-1].VehAvailCore.Reference.ID_Context

	searchRequest := &carrental.CarRentalRateRuleRequest{
		Reference: &carrental.Reference{
			ID_Context: idContext,
			Type:       "16",
		},
	}

	response := m.GetRateRule(searchRequest)

	result := &model.CarRentalRateRuleResult{}
	m.MappingRateRuleResponse(response, result)

	return &model.CarRentalRateRuleResponse{
		Result: result,
	}, idContext
}

func (m *CarRentalClient) GetExcessHash(vehicleCharges []*carrental.VehicleCharge, pricedCoverages []*carrental.PricedCoverage) string {
	descriptions := []string{}
	for _, item := range vehicleCharges {
		if strings.Contains(item.Description, "excess") {
			descriptions = append(descriptions, item.Description)
		}
	}
	for _, item := range pricedCoverages {
		if item.Charge != nil && strings.Contains(item.Charge.Description, "excess") {
			descriptions = append(descriptions, item.Charge.Description)
		}
	}
	//sort
	sort.Strings(descriptions)
	return utils.GetMD5Hash(strings.Join(descriptions, ","))
}

func (m *CarRentalClient) MakeBooking(clientReference string, bookingRequest *model.CarRentalBookingRequest, bookingId int) *carrental.VehResRS {
	searchRequest := &carrental.CarRentalReservationRequest{
		VehResRQCore: &carrental.VehResRQCore{
			UniqueID: &carrental.UniqueID{
				ID:   clientReference,
				Type: "14",
			},
			Customer: &carrental.Customer{
				Primary: &carrental.Primary{
					BirthDate: bookingRequest.Birthdate,
					PersonName: &carrental.PersonName{
						GivenName: bookingRequest.Firstname,
						Surname:   bookingRequest.Lastname,
					},
					Telephone: &carrental.Telephone{
						PhoneTechType: "1",
						PhoneNumber:   bookingRequest.Phone,
					},
					Email: bookingRequest.Email,
					Address: &carrental.Address{
						StreetNmbr:  bookingRequest.Street,
						AddressLine: bookingRequest.Address,
						CityName:    bookingRequest.City,
						PostalCode:  bookingRequest.PostalCode,
						StateProv: &carrental.StateProv{
							StateCode: bookingRequest.StateCode,
						},
					},
					CitizenCountryName: &carrental.CitizenCountryName{
						Code: bookingRequest.Country,
					},
				},
			},
			VehPref: &carrental.VehPref{
				Code: bookingRequest.IdContext,
			},
		},
	}
	if bookingRequest.HasAdditional {
		searchRequest.VehResRQCore.Customer.Additional = &carrental.Additional{
			BirthDate: bookingRequest.Birthdate2,
			PersonName: &carrental.PersonName{
				GivenName: bookingRequest.Firstname2,
				Surname:   bookingRequest.Lastname2,
			},
		}
	}

	if len(bookingRequest.SpecialEquipPrefs) > 0 {
		specialEquipPrefs := []*carrental.SpecialEquipPref{}
		for _, item := range bookingRequest.SpecialEquipPrefs {
			specialEquipPrefs = append(specialEquipPrefs, &carrental.SpecialEquipPref{
				EquipType: item.EquipType,
				Quantity:  item.Quantity,
			})
		}
		searchRequest.VehResRQCore.SpecialEquipPrefs = specialEquipPrefs
	}

	response := m.Reservation(searchRequest, bookingId)

	return response.SoapBody
}

func (m *CarRentalClient) CancelBooking(idContext string, surname string, bookingId int) *carrental.VehCancelResRS {
	cancelRequest := &carrental.CarRentalCancelReservationRequest{
		VehCancelRQCore: &carrental.VehCancelRQCore{
			CancelType: "Book",
			UniqueID: &carrental.UniqueID{
				ID_Context: idContext,
			},
			PersonName: &carrental.PersonName{
				Surname: surname,
			},
		},
	}

	response := m.Cancel(cancelRequest, bookingId)
	// str, _ := xml.Marshal(response)
	// fmt.Println("response", string(str))
	if response == nil {
		return nil
	}

	return response.SoapBody
}
