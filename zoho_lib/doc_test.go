package main

import (
	"fmt"
	"testing"

	"roomres/zoho_lib/doc"
)

func TestUpload(t *testing.T) {
	// conf := config.LoadConfiguration()
	docUploader := doc.NewDocUploaderProvider("1000.WUW6E6FUC3V3FV0DZOIJ6BRDRNYXEY", "e30f65c9b6677c5f5d9971f3e7100f30cacf33ea68", "1000.5d368b80ae81c49d5be7ba2ee9dea6dd.67374ffb490ea0ca013b6d9d61d02100", "p1qaz13d8f3d52cdd4a1d9384120ff8a1dba9")
	docUploader.RefreshAuthToken()
	err := docUploader.UploadDocument("test/text", "file.txt", []byte("Here is a test content...."))
	if err != nil {
		fmt.Printf("%+v\n", err)
	}

	fmt.Printf("Done\n")
}

/*
func TestUploadWithLargeFile(t *testing.T) {
	conf := config.LoadConfiguration()
	docUploader := doc.NewDocUploaderProvider(conf.ZohoSetting.AuthToken)

	dat, err := ioutil.ReadFile("g:/propeller promo.mp4")
	if err != nil {
		fmt.Printf("%+v\n", err)
		return
	}

	err = docUploader.UploadDocument("test1/sub1", "file.mp4", dat)
	if err != nil {
		fmt.Printf("%+v\n", err)
	}

	fmt.Printf("Done\n")
}

func TestUploadWithExtraLargeFile(t *testing.T) {
	conf := config.LoadConfiguration()
	docUploader := doc.NewDocUploaderProvider(conf.ZohoSetting.AuthToken)

	dat, err := ioutil.ReadFile("C:\\Users\\polar\\Downloads\\Activities.sketch")
	if err != nil {
		fmt.Printf("%+v\n", err)
		return
	}

	err = docUploader.UploadDocument("test1/Big", "Activities.sketch", dat)
	if err != nil {
		fmt.Printf("%+v\n", err)
	}

	fmt.Printf("Done\n")
}
*/
