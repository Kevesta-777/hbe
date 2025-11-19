package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	roomresutils "roomres/utils"
	"strconv"
	"strings"

	"github.com/disintegration/gift"
	"github.com/nfnt/resize"

	"github.com/go-errors/errors"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if len(os.Args) == 0 {
		return
	}

	port := os.Args[1]

	fmt.Printf("Starting on %s\n", port)

	http.HandleFunc("/imageservice", HandleImageService)

	fmt.Printf("Started on %s\n", port)

	http.ListenAndServe(":"+port, nil)
}

func CreateRootLogScope() roomresutils.ILog {
	return roomresutils.NewLog(
		roomresutils.LogSettings{
			AllowErrors:    true,
			AllowWarnings:  true,
			MaxAllowedInfo: roomresutils.EventTypeInfo1,
		},
		[]roomresutils.ILogProvider{roomresutils.NewConsoleLogProvider()}).StartLogScope(roomresutils.LogScopeRef{})
}

func HandleImageService(w http.ResponseWriter, r *http.Request) {

	logScope := CreateRootLogScope()

	defer func(logScope roomresutils.ILog) {
		if err := recover(); err != nil {

			logScope.LogEvent(roomresutils.EventTypeError,
				"HandleImageService ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			http.Error(w, "Internal Server Error", 500)

			return

		}
	}(logScope)

	originalUrls, ok := r.URL.Query()["urlenc"]

	if !ok || len(originalUrls) < 1 {

		originalUrls, ok = r.URL.Query()["url"]

		if !ok || len(originalUrls) < 1 {
			log.Println("Url Param 'url' is missing")
			return
		}
	} else {

		for i, _ := range originalUrls {

			var err error

			originalUrls[i], err = roomresutils.DecryptText(originalUrls[i])

			if err != nil {
				log.Println("Url decryption error :" + err.Error())
				return
			}
		}
	}

	sizes, sizeOk := r.URL.Query()["size"]

	if !sizeOk || len(sizes) < 1 {
		log.Println("Url Param 'size' is missing")
		return
	}

	originalUrl, size := originalUrls[0], sizes[0]

	sizeDims := strings.Split(size, "x")

	var dX, dY int
	var err error

	dX, err = strconv.Atoi(sizeDims[0])

	if err != nil {
		log.Println("Url Param 'dX' is wrong")
		return
	}

	dY, err = strconv.Atoi(sizeDims[1])

	if err != nil {
		log.Println("Url Param 'dY' is wrong")
		return
	}

	img, imgErr := DownloadOriginalImage(originalUrl)

	if imgErr != nil {
		log.Printf("Url Param 'dY' is wrong %v\n", imgErr)
		return
	}

	var outputImage image.Image

	if dX == 0 && dY == 0 {
		outputImage = img
	} else {
		outputImage = ResizeImage(img, dX, dY)
	}

	w.Header().Set("Content-Type", "image/jpeg")

	jpeg.Encode(w, outputImage, &jpeg.Options{Quality: 90})
}

func DownloadOriginalImage(imageUrl string) (result image.Image, err error) {

	client := http.Client{}

	var req *http.Request
	var reqErr error

	req, reqErr = http.NewRequest("GET", imageUrl, nil)

	if reqErr != nil {
		return nil, reqErr
	}

	resp, respErr := client.Do(req)

	if respErr != nil {
		return nil, respErr
	}

	responseBody, readErr := ioutil.ReadAll(resp.Body)

	if readErr != nil {
		return nil, readErr
	}

	reader := bytes.NewReader(responseBody)

	img, _, imageErr := image.Decode(reader)

	if imageErr != nil {
		return nil, imageErr
	}

	return img, nil
}

type SubImager interface {
	SubImage(r image.Rectangle) image.Image
}

func ResizeImageObject1(original image.Image, dX, dY int) image.Image {

	return resize.Resize(uint(dX), uint(dY), original, resize.Lanczos3)
}

func ResizeImageObject2(original image.Image, dX, dY int) image.Image {

	filter := gift.Resize(dX, dY, gift.LanczosResampling)

	g := gift.New(filter)
	dst := image.NewNRGBA(g.Bounds(original.Bounds()))
	g.Draw(dst, original)

	return dst
}

func ResizeImage(original image.Image, dX, dY int) image.Image {

	var result image.Image

	originalDx, originalDy := original.Bounds().Dx(), original.Bounds().Dy()

	ratioX, ratioY := float64(dX)/float64(originalDx), float64(dY)/float64(originalDy)

	var tmpImage image.Image

	resizeByX := false

	if ratioX < 1.0 && ratioY < 1.0 {
		resizeByX = ratioX > ratioY
	} else if ratioX > 1.0 {

		if ratioY > 1.0 {
			resizeByX = ratioY > ratioX
		} else {
			resizeByX = true
		}
	}

	if resizeByX {

		tmpImage = ResizeImageObject2(original, dX, 0)

	} else {

		tmpImage = ResizeImageObject2(original, 0, dY)
	}

	var targetRect image.Rectangle
	targetRect.Min, targetRect.Max = tmpImage.Bounds().Min, tmpImage.Bounds().Max

	currentDx, currentDy := tmpImage.Bounds().Dx(), tmpImage.Bounds().Dy()

	deltaX, deltaY := currentDx-dX, currentDy-dY

	if deltaX > 0 {

		halfDelta := int(deltaX / 2.0)

		targetRect.Min.X = tmpImage.Bounds().Min.X + halfDelta
		targetRect.Max.X = tmpImage.Bounds().Max.X - (deltaX - halfDelta)
	}

	if deltaY > 0 {

		halfDelta := int(deltaY / 2.0)

		targetRect.Min.Y = tmpImage.Bounds().Min.Y + halfDelta
		targetRect.Max.Y = tmpImage.Bounds().Max.Y - (deltaY - halfDelta)
	}

	result = tmpImage.(SubImager).SubImage(targetRect)

	return result
}
