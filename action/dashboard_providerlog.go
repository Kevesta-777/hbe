package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sort"
)

type ProviderlogAction struct {
	Context *rrcontext.Context

	ProviderlogRepository         repository.IProviderlogRepository
	ProviderActivityLogRepository repository.IProviderActivityLogRepository
	ProviderRepository            repository.IProviderRepository
}

func NewProviderlogAction(context *rrcontext.Context) *ProviderlogAction {

	return &ProviderlogAction{
		Context: context,

		ProviderlogRepository:         context.RepositoryFactory.CreateProviderlogRepository(),
		ProviderActivityLogRepository: context.RepositoryFactoryLog.CreateProviderActivityLogRepository(),
		ProviderRepository:            context.RepositoryFactory.CreateProviderRepository(),
	}
}

func (m *ProviderlogAction) GetProviderActionLog(request *model.ProviderActionLogSearch) []*model.ProviderActionlog {

	actionId := request.ActionId
	providerId := request.ProviderId
	items := m.ProviderActivityLogRepository.ListByActionId(actionId, providerId)

	sort.Slice(items, func(i, j int) bool {
		return items[i].GeneratedAt.Before(items[j].GeneratedAt)
	})

	providers := m.ProviderRepository.Map()

	newItems := []*model.ProviderActionlog{}

	for _, item := range items {

		providerName := ""

		if provider, ok := providers[item.ProviderId]; ok {
			providerName = provider.Name
		}

		logTypeName := ""
		if item.LogTypeId == model.ProviderActivityType_HotelDetailsRequest {
			logTypeName = model.ProviderLogTypeName_HotelDetailsRequest
		}
		if item.LogTypeId == model.ProviderActivityType_HotelDetailsResponse {
			logTypeName = model.ProviderLogTypeName_HotelDetailsResponse
		}
		if item.LogTypeId == model.ProviderActivityType_BookingDetailsRequest {
			logTypeName = model.ProviderLogTypeName_BookingDetailsRequest
		}
		if item.LogTypeId == model.ProviderActivityType_BookingDetailsResponse {
			logTypeName = model.ProviderLogTypeName_BookingDetailsResponse
		}
		providerlog := &model.ProviderActionlog{
			Id:            item.Id,
			LogData:       item.LogData,
			GeneratedDate: item.GeneratedAt.Format(utils.LayoutYYYYMMDDHHMMSS),
			Name:          providerName,
			LogTypeName:   logTypeName,
		}

		newItems = append(newItems, providerlog)
	}
	return newItems
}

func (m *ProviderlogAction) GetProviderlogs(request *model.ProviderlogSearch) []*model.Providerlog {

	bookingId := request.BookingId
	items := m.ProviderlogRepository.FindProviderlogs(bookingId)
	if items == nil {
		return nil
	}
	newItems := []*model.Providerlog{}
	for _, item := range items {
		providerlog := &model.Providerlog{
			Id:            item.Id,
			ProviderId:    item.ProviderId,
			RequestTypeId: item.RequestTypeId,
			BookingId:     item.BookingId,
			RequestedAt:   item.RequestedAt,
			CreatedAt:     item.CreatedAt,
		}

		if item.ActionId.Valid {
			providerlog.ActionId = item.ActionId.String
		}

		requestDetails := &repository.RequestDetails{}
		err := json.Unmarshal([]byte(item.DetailsJson), &requestDetails)
		if err != nil {
			fmt.Println("Unmarshal Error!", err)
		}

		providerlog.RequestDetails = requestDetails
		newItems = append(newItems, providerlog)
	}
	return newItems
}
