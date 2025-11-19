package hotelprovidercontent

import (
	"encoding/json"
	"roomres/repository"
	"strings"
)

//descriptions model
type Descriptions struct {
	Descriptions []*Description
}

type Description struct {
	Type string
	Body string
}

func (m *Descriptions) GetByTypeName(typeName string) *Description {

	typeNameLower := strings.ToLower(typeName)

	for _, description := range m.Descriptions {

		if strings.ToLower(description.Type) == typeNameLower {

			return description
		}
	}

	return nil
}

func NewDescriptions(hotelProviderContent *repository.HotelProviderContent) *Descriptions {

	if hotelProviderContent == nil {
		return nil
	}

	var descriptions *Descriptions

	err := json.Unmarshal([]byte(hotelProviderContent.ContentItemData), &descriptions)

	if err != nil {

		return nil
	}

	return descriptions
}
