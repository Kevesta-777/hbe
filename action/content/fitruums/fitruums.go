package fitruums

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"os"
	"roomres/hbemodels"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
	"time"
)

type FitruumsAction struct {
	Context                        *rrcontext.Context
	HbeClient                      *hbemodels.HbeClient
	DsRoomRepository               repository.IDsRoomRepository
	DsHotelRepository              repository.IDsHotelRepository
	BookingRepository              repository.IBookingRepository
	DsAvailabilityRepository       repository.IDsAvailabilityRepository
	DsSoldRepository               repository.IDsSoldRepository
	DsRateRepository               repository.IDsRateRepository
	HotelProviderContentRepository repository.IHotelProviderContentRepository
	Log                            utils.ILog
}

// our struct which contains the complete
// array of all Users in the file

type RoomType struct {
	Id       string   `xml:"Id"`
	ImageIds []string `xml:"ImageIds>ImageId"`
}

type Hotel struct {
	XMLName   xml.Name   `xml:"Hotel"`
	Id        string     `xml:"Id"`
	RoomTypes []RoomType `xml:"RoomTypes>RoomType"`
}

type RoomTypeCache struct {
	XMLName xml.Name `xml:"RoomTypeCache"`
	Hotels  []Hotel  `xml:"Hotels>Hotel"`
}

func NewFitruumsAction(context *rrcontext.Context) *FitruumsAction {

	return &FitruumsAction{
		Context:                        context,
		HotelProviderContentRepository: context.RepositoryFactory.CreateHotelProviderContentRepository(),
	}
}

func (m *FitruumsAction) LoadXml(fileName string) {
	fmt.Println("Load Xml started...")
	// Open our xmlFile
	xmlFile, err := os.Open(fileName)
	// if we os.Open returns an error then handle it
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Successfully Opened ", fileName)
	// defer the closing of our xmlFile so that we can parse it later on
	defer xmlFile.Close()

	// read our opened xmlFile as a byte array.
	byteValue, _ := ioutil.ReadAll(xmlFile)

	// we initialize our Users array
	var roomCache RoomTypeCache
	// we unmarshal our byteArray which contains our
	// xmlFiles content into 'users' which we defined above
	xml.Unmarshal(byteValue, &roomCache)

	for i, hotel := range roomCache.Hotels {

		/*
			if hotel.Id != "66601" {
				continue
			}

		*/

		rooms := &hotelprovidercontent.Rooms{Rooms: []*hotelprovidercontent.Room{}}
		for _, roomType := range hotel.RoomTypes {

			if len(roomType.ImageIds) == 0 {
				continue
			}

			room := &hotelprovidercontent.Room{Code: roomType.Id}
			image := &hotelprovidercontent.RoomImage{}
			for _, imageId := range roomType.ImageIds {
				imgPath := "https://hotelimages.sunhotels.net/HotelInfo/hotelImage.aspx?id=" + imageId
				roomImageUrl := &hotelprovidercontent.RoomImageUrl{
					ImageUrl: imgPath,
				}

				image.Urls = append(image.Urls, roomImageUrl)
			}
			room.Images = append(room.Images, image)
			rooms.Rooms = append(rooms.Rooms, room)
		}
		itemData, _ := json.Marshal(rooms)

		hotelRef := fmt.Sprintf("%s%s" /*hotel.DestinationCode*/, "wbb_", hotel.Id)

		item := &repository.HotelProviderContent{
			ProviderId:      models.Webbeds,
			HotelRef:        hotelRef,
			ContentItemEnum: repository.ContentItemEnum_Rooms,
			ContentItemData: string(itemData),
			UpdatedAt:       time.Now().UTC(),
		}

		var current = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(models.Webbeds, hotelRef, repository.ContentItemEnum_Rooms)

		if current == nil {
			m.HotelProviderContentRepository.Create(item)
		} else {

			current.ContentItemData = item.ContentItemData
			current.UpdatedAt = item.UpdatedAt
			m.HotelProviderContentRepository.UpdateData(current)
		}

		if i%100 == 0 {
			fmt.Println("Hotel X is saved..", i)
		}

	}
}

func (m *FitruumsAction) LoadXmlSeq(fileName string) {
	fmt.Println("Load Xml started...")
	// Open our xmlFile
	xmlFile, err := os.Open(fileName)
	// if we os.Open returns an error then handle it
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Successfully Opened ", fileName)
	// defer the closing of our xmlFile so that we can parse it later on
	defer xmlFile.Close()

	bufReader := bufio.NewReader(xmlFile)

	hotelBuf := bytes.NewBufferString("")
	hotelCounter := 0

	for {
		line, _, err := bufReader.ReadLine()

		if err != nil {
			fmt.Println(err)
			break
		}

		lineStr := strings.Trim(strings.Trim(string(line), " "), "\t")

		if lineStr == "<Hotel>" {
			hotelBuf = bytes.NewBufferString(lineStr)
			continue
		}

		if lineStr == "</Hotel>" {
			hotelBuf.WriteString(lineStr)

			var hotel *Hotel

			err := xml.Unmarshal(hotelBuf.Bytes(), &hotel)

			if err != nil {
				fmt.Println(err)
				continue
			}

			m.ImportHotelRoomContent(hotel)

			if hotelCounter%100 == 0 {
				fmt.Println("Imported Hotel ", hotelCounter)
			}

			hotelCounter++

			continue
		}

		hotelBuf.WriteString(string(line))
	}

}

func (m *FitruumsAction) ImportHotelRoomContent(hotel *Hotel) {

	/*
		if hotel.Id != "66601" {
			return
		}
		fmt.Println("IMPORTEd")

	*/

	rooms := &hotelprovidercontent.Rooms{Rooms: []*hotelprovidercontent.Room{}}
	for _, roomType := range hotel.RoomTypes {

		if len(roomType.ImageIds) == 0 {
			continue
		}

		room := &hotelprovidercontent.Room{Code: roomType.Id}
		image := &hotelprovidercontent.RoomImage{}
		for _, imageId := range roomType.ImageIds {
			imgPath := "https://hotelimages.sunhotels.net/HotelInfo/hotelImage.aspx?id=" + imageId
			roomImageUrl := &hotelprovidercontent.RoomImageUrl{
				ImageUrl: imgPath,
			}

			image.Urls = append(image.Urls, roomImageUrl)
		}
		room.Images = append(room.Images, image)
		rooms.Rooms = append(rooms.Rooms, room)
	}
	itemData, _ := json.Marshal(rooms)

	hotelRef := fmt.Sprintf("%s%s" /*hotel.DestinationCode*/, "wbb_", hotel.Id)

	item := &repository.HotelProviderContent{
		ProviderId:      models.Webbeds,
		HotelRef:        hotelRef,
		ContentItemEnum: repository.ContentItemEnum_Rooms,
		ContentItemData: string(itemData),
		UpdatedAt:       time.Now().UTC(),
	}

	var current = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(models.Webbeds, hotelRef, repository.ContentItemEnum_Rooms)

	if current == nil {
		m.HotelProviderContentRepository.Create(item)
	} else {

		current.ContentItemData = item.ContentItemData
		current.UpdatedAt = item.UpdatedAt
		m.HotelProviderContentRepository.UpdateData(current)
	}
}
