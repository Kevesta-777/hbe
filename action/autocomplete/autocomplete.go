package autocomplete

import (
	"encoding/json"
	"fmt"
	"os"
	"roomres/autocomplete"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

const (
	AutocompleteActionServiceExt       string = "autocomplete"
	AutocompleteActionHotelsServiceExt string = "autocompletehotels"
)

type AutocompleteAction struct {
	Context *rrcontext.Context

	ProxyClient            *utils.ProxyClient
	AutocompleteRepository repository.IAutocompleteRepository
	Headers                map[string]string
}

func NewAutocompleteAction(context *rrcontext.Context) *AutocompleteAction {
	return &AutocompleteAction{
		Context: context,

		ProxyClient:            utils.NewProxyClient(os.Getenv("ROOMRES_AUTOCOMPLETE_SERVICE"), context.Log),
		AutocompleteRepository: context.RepositoryFactory.CreateAutocompleteRepository(),
		Headers: map[string]string{
			"Hbe-Signature": os.Getenv("HBE_SIGNATURE"),
		},
	}
}

func (m *AutocompleteAction) GetDestinationAutosuggestions(request *autocomplete.AutocompleteRequest) *autocomplete.AutocompleteResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	var response autocomplete.AutocompleteResponse

	requestBody, err := json.Marshal(request)

	if err != nil {

		logScope.LogEvent(utils.EventTypeError, "GetDestinationAutosuggestions - serialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "GetDestinationAutosuggestions - serialization", err.Error())

		return &response
	}

	var responseBody []byte

	responseBody, err = m.ProxyClient.Post(m.Headers, AutocompleteActionServiceExt, requestBody)

	if err != nil {

		logScope.LogEvent(utils.EventTypeError, "GetDestinationAutosuggestions - request", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "GetDestinationAutosuggestions - request", err.Error())

		return &response
	}

	var destinations []*autocomplete.PreparedDestination

	err = json.Unmarshal(responseBody, &destinations)

	if err != nil {

		logScope.LogEvent(utils.EventTypeError, "GetDestinationAutosuggestions - request", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "GetDestinationAutosuggestions - response", fmt.Sprintf("%s", responseBody))
		logScope.LogEvent(utils.EventTypeError, "GetDestinationAutosuggestions - response", err.Error())

		return &response
	}

	response.Destinations = destinations

	return &response
}

func (m *AutocompleteAction) GetHotelAutosuggestions(request *autocomplete.AutocompleteHotelsRequest) *autocomplete.AutocompleteResponse {

	logScope := m.Context.Log.StartLogScope(utils.LogScopeRef{})

	var response autocomplete.AutocompleteResponse

	requestBody, err := json.Marshal(request)

	if err != nil {

		logScope.LogEvent(utils.EventTypeError, "GetHotelAutosuggestions - serialization", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "GetHotelAutosuggestions - serialization", err.Error())

		return &response
	}

	var responseBody []byte

	responseBody, err = m.ProxyClient.Post(m.Headers, AutocompleteActionHotelsServiceExt, requestBody)

	if err != nil {

		logScope.LogEvent(utils.EventTypeError, "GetHotelAutosuggestions - request", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "GetHotelAutosuggestions - request", err.Error())

		return &response
	}

	var destinations []*autocomplete.PreparedDestination

	err = json.Unmarshal(responseBody, &destinations)

	if err != nil {

		logScope.LogEvent(utils.EventTypeError, "GetHotelAutosuggestions - request", fmt.Sprintf("%v", request))
		logScope.LogEvent(utils.EventTypeError, "GetHotelAutosuggestions - response", fmt.Sprintf("%s", responseBody))
		logScope.LogEvent(utils.EventTypeError, "GetHotelAutosuggestions - response", err.Error())

		return &response
	}

	response.Destinations = destinations

	return &response
}

func (m *AutocompleteAction) GetIdByHotelId(request *autocomplete.AutocompleteIdByHotelIdRequest) *repository.Autocomplete {

	autocompletes := m.AutocompleteRepository.ListByTypeAndHotelList("Hotels", request.HotelId)
	if len(autocompletes) > 0 {
		return autocompletes[0]
	}

	return nil
}
