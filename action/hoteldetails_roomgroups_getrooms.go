package action

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"roomres/constants"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	"roomres/utils"
	"strconv"
)

func (m *HotelDetailAction) GetRoomsWithCache(request *model.HotelDetailRequest) ([]*models.HotelSearchResponse, map[int]*hotelprovidercontent.Rooms) {

	type HotelRoomCacheItem struct {
		SupplierRoomRates []*models.HotelSearchResponse
		RoomContent       map[int]*hotelprovidercontent.Rooms
	}

	//fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "Point 1")

	if m.Context.RemoteCacheClient == nil {
		fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "m.Context.RemoteCacheClient == nil")
		return m.GetRooms(request)
	}

	cacheKey := request.GetCacheKey()

	//fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "Point 2", cacheKey)

	cacheItem, cacheErr := m.Context.RemoteCacheClient.Get(cacheKey)

	//fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "Point 3", cacheErr)

	if cacheErr == nil {

		var hotelRoomCacheItem HotelRoomCacheItem

		buff := bytes.NewBuffer(cacheItem.Value)
		dec := gob.NewDecoder(buff)
		err := dec.Decode(&hotelRoomCacheItem)

		if err == nil {

			fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", cacheKey, len(cacheItem.Value), len(hotelRoomCacheItem.RoomContent), len(hotelRoomCacheItem.SupplierRoomRates))

			return hotelRoomCacheItem.SupplierRoomRates, hotelRoomCacheItem.RoomContent
		}
	}

	//fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "Point 4")

	supplierRoomRates, roomContent := m.GetRooms(request)

	hotelRoomCacheItem := &HotelRoomCacheItem{
		SupplierRoomRates: supplierRoomRates,
		RoomContent:       roomContent,
	}

	keysToDelete := []int{}
	for key, value := range hotelRoomCacheItem.RoomContent {
		if value == nil {
			keysToDelete = append(keysToDelete, key)
		}
	}

	for _, key := range keysToDelete {
		delete(hotelRoomCacheItem.RoomContent, key)
	}

	buff := new(bytes.Buffer)
	enc := gob.NewEncoder(buff)
	err := enc.Encode(hotelRoomCacheItem)

	if err != nil {
		fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "Point 5", err)
	}

	if err == nil {

		//fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "Point 6")

		hotelPageCacheTimeOut, err1 := strconv.Atoi(os.Getenv("HOTELPAGE_CACHE_TIMEOUT"))

		if err1 != nil {
			hotelPageCacheTimeOut = constants.HOTELPAGE_CACHE_TIMEOUT_DEFAULT
		}

		cacheItem := &utils.CacheItem{
			Key:        cacheKey,
			Value:      buff.Bytes(),
			Expiration: hotelPageCacheTimeOut,
		}

		go m.Context.RemoteCacheClient.Set(cacheItem)
	}

	//fmt.Println("(m *HotelDetailAction) GetRoomsWithCache", "Point 7")

	return hotelRoomCacheItem.SupplierRoomRates, hotelRoomCacheItem.RoomContent
}
