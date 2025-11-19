package hbesearchlib

import (
	"roomres/hbemodels/models"
)

type DoNothingSearchPreProcessor struct {
}

func (m *DoNothingSearchPreProcessor) Process(hotelSearchResponse *models.HotelSearchResponse) *models.HotelSearchResponse {
	return hotelSearchResponse
}

type ISearchPreProcessor interface {
	Process(hotelSearchResponse *models.HotelSearchResponse) *models.HotelSearchResponse
}

type SearchPreProcessorFactory struct {
}

func NewSearchPreProcessorFactory() *SearchPreProcessorFactory {
	return &SearchPreProcessorFactory{}
}

func (m *SearchPreProcessorFactory) CreateSearchPreProcessor(providerId int) ISearchPreProcessor {

	switch providerId {
	default:
		return ISearchPreProcessor(&DoNothingSearchPreProcessor{})
	}

}
