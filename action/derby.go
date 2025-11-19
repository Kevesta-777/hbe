package action

import (
	"roomres/providers/derby"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type DerbyAction struct {
	Context *rrcontext.Context

	HotelMappingRepository repository.IHotelMappingRepository
	DerbyClient            *derby.DerbyClient
}

func NewDerbyAction(context *rrcontext.Context) *DerbyAction {
	derbyProfile := context.Profile.GetVariableValueOrEmpty(repository.DerbySettingsEnum)

	return &DerbyAction{
		Context:                context,
		HotelMappingRepository: context.RepositoryFactory.CreateHotelMappingRepository(),
		DerbyClient:            derby.NewHotelBookingProviderByDbProfile(derbyProfile, context.Log),
	}
}

func (m *DerbyAction) Setup() error {
	hotelIds := m.GetDerbyHotelIds()

	batchSize := 10
	batchCount := len(hotelIds) / batchSize
	if len(hotelIds) > batchCount*batchSize {
		batchCount++
	}
	for i := 0; i < batchCount; i++ {
		start := batchSize * i
		end := batchSize*(i+1) //- 1
		if end > len(hotelIds) /*-1*/ {
			end = len(hotelIds) /*- 1*/
		}

		if start == end {
			break
		}

		m.DerbyClient.SetupHotel(hotelIds[start:end])
	}

	return nil
}

//Destinations
func (m *DerbyAction) GetDerbyHotelIds() []string {
	hotelMappings := m.HotelMappingRepository.ListProviderHotelMapping(derby.DerbyProviderId)
	hotelIds := []string{}
	for _, hotelMapping := range hotelMappings {
		supplierId := utils.ExtractSupplierHotelId(derby.DerbyHotelPrefix, hotelMapping.SupplierId)
		hotelIds = append(hotelIds, supplierId)
	}

	return hotelIds
}
