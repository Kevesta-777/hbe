package main

import (
	"csvreader"
	"fmt"
	"log"
	"os"
	roomresutils "roomres/utils"

	"github.com/joho/godotenv"
)

const UrlTemplate string = "https://images.room-res.com/imageservice?size=400x300&urlenc=%s"

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) == 0 {
		return
	}

	hotelimagefilenamein := os.Args[1]

	ProduceEncryptedHotelImage(hotelimagefilenamein)

}

func ProduceEncryptedHotelImage(hotelimagefilenamein string) {

	var reader = csvreader.NewCsvFileReaderSep(-1, hotelimagefilenamein, "\t")

	defer reader.Close()

	for reader.Read() {

		imageUrl := reader.GetCurrentByIndex(5)
		imageUrlEnc, err := roomresutils.EncryptText(imageUrl)

		if err != nil {
			panic(err)
		}

		finalUrl := fmt.Sprintf(UrlTemplate, imageUrlEnc)

		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\t\n",
			reader.GetCurrentByIndex(0),
			reader.GetCurrentByIndex(1),
			reader.GetCurrentByIndex(2),
			reader.GetCurrentByIndex(3),
			reader.GetCurrentByIndex(4),
			finalUrl)
	}

}
