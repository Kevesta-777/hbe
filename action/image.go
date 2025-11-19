package action

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"net/http"
	"roomres/model"
	"roomres/rrcontext"
)

type ImageAction struct {
	Context *rrcontext.Context
}

func NewImageAction(context *rrcontext.Context) *ImageAction {
	return &ImageAction{
		Context: context,
	}
}

func (m *ImageAction) ProxyImage(originalUrl string) *model.Image {

	var image *model.Image

	image = m.DownloadImage(originalUrl)

	return image
}

func (m *ImageAction) DownloadImage(imageUrl string) *model.Image {

	fmt.Println("request", imageUrl)

	req, reqErr := http.NewRequest("GET", imageUrl, nil)

	if reqErr != nil {

		fmt.Println(reqErr)

		return nil
	}

	res, resErr := http.DefaultClient.Do(req)

	fmt.Println("request 1")

	if resErr != nil {

		fmt.Println(resErr)

		return nil
	}

	image := &model.Image{Headers: map[string]string{}}

	for headerKey, headerValues := range res.Header {
		image.Headers[headerKey] = headerValues[0]
	}


	defer res.Body.Close()

	reader := bufio.NewReader(res.Body)

	var err error

	image.Body, err = ioutil.ReadAll(reader)

	fmt.Println("request 2")

	if err != nil {
		fmt.Println(err)

		return nil
	}

	fmt.Println("image size : ", len(image.Body))

	return image
}
