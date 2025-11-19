package model

import (
	"bytes"
	"strconv"
	"strings"
)

func (m *HotelDetailRequest) GetCacheKey() string {

	keyItems := []string{
		"hotelpage",
		strconv.Itoa(m.AgencyId),
		strconv.Itoa(m.UserId),
		strconv.Itoa(m.HotelFilterId),
		strconv.Itoa(m.ProviderId),
		m.CheckIn,
		m.CheckOut,
		m.GetRequestedRoomsKey(),
		m.ExternalRef,
		strconv.Itoa(m.StrategyGroupId),
	}

	return strings.Join(keyItems, "-")
}

func (m *HotelDetailRequest) GetRequestedRoomsKey() string {

	var key bytes.Buffer

	for _, room := range m.RequestedRooms {
		key.WriteString(strconv.Itoa(room.Adults))
		key.WriteString("-")
		key.WriteString(strconv.Itoa(room.Children))
		key.WriteString("-")
		key.WriteString(strconv.Itoa(room.Cots))
		key.WriteString("-")
		for _, age := range room.ChildAges {
			key.WriteString(strconv.Itoa(age.Age))
			key.WriteString("-")
		}
	}

	return key.String()
}
