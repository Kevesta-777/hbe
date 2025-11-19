package dida

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"roomres/hbemodels/models"
	"roomres/model/dida"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"strings"
	"time"
)

type RoomType struct {
	Id       string   `json:"Id"`
	ImageIds []string `json:"ImageIds"`
}

type Hotel struct {
	Id        string     `json:"Id"`
	RoomTypes []RoomType `json:"RoomTypes"`
}

func (m *DidaClientAction) GetHotelRoomImages(hotelId, fileName string) (roomImages []*dida.RoomImageData) {

	// Open the CSV file for reading
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	// Create a CSV reader
	reader := csv.NewReader(file)
	reader.Comma = '|'

	// Read the header row to identify the column indices
	header, err := reader.Read()
	if err != nil {
		fmt.Printf("Error reading CSV header: %v\n", err)
		return
	}

	// Find the indices of the columns you want to check
	hotelIDIndex := -1
	for i, column := range header {
		if strings.Contains(column, "HotelID") {
			hotelIDIndex = i
			break
		}
	}

	if hotelIDIndex == -1 {
		fmt.Println("HotelID column not found in CSV header.")
		return
	}

	hotelRoomImages := []*dida.RoomImageData{}

	// Iterate through the records and find the rows with HotelID 39625
	for {
		record, err := reader.Read()
		if err != nil {
			break // Reached the end of the file
		}
		if record[3] == "False" {
			continue
		}

		if len(record) > hotelIDIndex && record[hotelIDIndex] == hotelId {
			// Found a record with the desired HotelID
			fmt.Println("Found a matching record:")
			for i, value := range record {
				fmt.Printf("%s: %s\n", header[i], value)
			}
			hotelRoomImages = append(hotelRoomImages, &dida.RoomImageData{
				HotelID:      record[0],
				RoomID:       record[1],
				ImageUrl:     record[2],
				DefaultImage: record[3],
			})
			fmt.Println()
		}
	}

	return hotelRoomImages
}

func (m *DidaClientAction) ListHotelRoomImages(fileName string) (roomImages []*dida.RoomImageData) {

	// Open the CSV file for reading
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	// Create a CSV reader
	reader := csv.NewReader(file)
	reader.Comma = '|'

	// Read the header row to identify the column indices
	header, err := reader.Read()
	if err != nil {
		fmt.Printf("Error reading CSV header: %v\n", err)
		return
	}

	// Find the indices of the columns you want to check
	hotelIDIndex := -1
	for i, column := range header {
		if strings.Contains(column, "HotelID") {
			hotelIDIndex = i
			break
		}
	}

	if hotelIDIndex == -1 {
		fmt.Println("HotelID column not found in CSV header.")
		return
	}

	hotelRoomImages := []*dida.RoomImageData{}

	cnt := 0
	for {
		record, err := reader.Read()
		if err != nil || cnt > 100 {
			cnt = 0
			break // Reached the end of the file
		}
		if record[3] == "False" {
			continue
		}

		if len(record) > hotelIDIndex {
			// Found a record with the desired HotelID
			fmt.Println("Found a matching record:", cnt)
			for i, value := range record {
				fmt.Printf("%s: %s\n", header[i], value)
			}
			hotelRoomImages = append(hotelRoomImages, &dida.RoomImageData{
				HotelID:      record[0],
				RoomID:       record[1],
				ImageUrl:     record[2],
				DefaultImage: record[3],
			})
			cnt++
		}
	}

	return hotelRoomImages
}

func (m *DidaClientAction) ProcessRoomContentFile(fileName string) {
	// Open the CSV file for reading
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	// Create a CSV reader
	reader := csv.NewReader(file)
	reader.Comma = '|'

	// Read the header row to identify the column indices
	header, err := reader.Read()
	if err != nil {
		fmt.Printf("Error reading CSV header: %v\n", err)
		return
	}

	// Find the indices of the columns you want to check
	hotelIDIndex := -1
	roomIDIndex := -1
	imageIndex := -1
	defaultImageIndex := -1

	for i, column := range header {
		if strings.Contains(column, "HotelID") {
			hotelIDIndex = i
		}
		if strings.Contains(column, "RoomID") {
			roomIDIndex = i
		}
		if strings.Contains(column, "ImageUrl") {
			imageIndex = i
		}
		if strings.Contains(column, "DefaultImage") {
			defaultImageIndex = i
		}
	}

	if hotelIDIndex == -1 || roomIDIndex == -1 || imageIndex == -1 || defaultImageIndex == -1 {
		fmt.Println("Required columns not found in CSV header.")
	}

	// hotels := make(map[string]*Hotel)

	var currentHotelID string
	var currentHotel *Hotel

	cnt := 0
	for {
		record, err := reader.Read()
		if err != nil /* || cnt > 10 */ {
			cnt = 0
			break // Reached the end of the file
		}

		hotelID := record[hotelIDIndex]
		roomID := record[roomIDIndex]
		image := record[imageIndex]
		defaultImage := record[defaultImageIndex]

		if defaultImage == "False" {
			continue
		}

		// Check if the hotel ID has changed or it's the first record
		if currentHotelID != hotelID {
			// If a hotel was being processed, call ImportHotelRoomContent
			if currentHotel != nil {
				m.ImportHotelRoomContent(currentHotel)
			}

			// Initialize the current hotel and ID
			currentHotel = &Hotel{Id: hotelID}
			currentHotelID = hotelID
		}

		// Find or create the room type for the current hotel
		found := false
		for i, roomType := range currentHotel.RoomTypes {
			if roomType.Id == roomID {
				currentHotel.RoomTypes[i].ImageIds = append(currentHotel.RoomTypes[i].ImageIds, image)
				found = true
				break
			}
		}

		if !found {
			currentHotel.RoomTypes = append(currentHotel.RoomTypes, RoomType{
				Id:       roomID,
				ImageIds: []string{image},
			})
		}
		cnt++
	}

	// After the loop, call ImportHotelRoomContent for the last hotel
	if currentHotel != nil {
		m.ImportHotelRoomContent(currentHotel)
	}

}

func (m *DidaClientAction) ImportHotelRoomContent(hotel *Hotel) {

	rooms := &hotelprovidercontent.Rooms{Rooms: []*hotelprovidercontent.Room{}}

	for _, roomType := range hotel.RoomTypes {

		if len(roomType.ImageIds) == 0 {
			continue
		}

		room := &hotelprovidercontent.Room{Code: roomType.Id}
		image := &hotelprovidercontent.RoomImage{}
		for _, imgPath := range roomType.ImageIds {
			roomImageUrl := &hotelprovidercontent.RoomImageUrl{
				ImageUrl: imgPath,
			}

			image.Urls = append(image.Urls, roomImageUrl)
		}
		room.Images = append(room.Images, image)
		rooms.Rooms = append(rooms.Rooms, room)
	}
	itemData, _ := json.Marshal(rooms)

	hotelRef := fmt.Sprintf("%s%s", "dida_", hotel.Id)

	item := &repository.HotelProviderContent{
		ProviderId:      models.Dida,
		HotelRef:        hotelRef,
		ContentItemEnum: repository.ContentItemEnum_Rooms,
		ContentItemData: string(itemData),
		UpdatedAt:       time.Now().UTC(),
	}

	var current = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(models.Dida, hotelRef, repository.ContentItemEnum_Rooms)

	if current == nil {
		m.HotelProviderContentRepository.Create(item)
	} else {

		current.ContentItemData = item.ContentItemData
		current.UpdatedAt = item.UpdatedAt
		m.HotelProviderContentRepository.UpdateData(current)
	}

}
