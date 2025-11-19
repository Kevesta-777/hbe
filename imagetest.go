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

	"github.com/disintegration/gift"
	"github.com/nfnt/resize"
)

func main1() {
	// open "test.jpg"
	file, err := os.Open("test.jpg")
	if err != nil {
		log.Fatal(err)
	}

	// decode jpeg into image.Image
	img, err := jpeg.Decode(file)
	if err != nil {
		log.Fatal(err)
	}
	file.Close()

	// resize to width 1000 using Lanczos resampling
	// and preserve aspect ratio
	//m := resize.Resize(1000, 0, img, resize.Lanczos3)

	m := ResizeImage(img, 200, 100)

	out, err := os.Create("test_resized.jpg")
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	// write new image to file
	jpeg.Encode(out, m, &jpeg.Options{Quality: 100})
}

func main() {

	img, err := DownloadOriginalImage(`https://photos.hotelbeds.com/giata/13/133144/133144a_hb_w_004.jpg`)

	// resize to width 1000 using Lanczos resampling
	// and preserve aspect ratio
	//m := resize.Resize(1000, 0, img, resize.Lanczos3)

	m := ResizeImage(img, 300, 300)

	out, err := os.Create("test_resized.jpg")
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	// write new image to file
	jpeg.Encode(out, m, &jpeg.Options{Quality: 100})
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

	fmt.Printf("ratios %.4f, %.4f", ratioX, ratioY)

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
	//result = tmpImage

	return result
}
