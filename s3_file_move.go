package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"roomres/config"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/cavaliercoder/grab"
)

func main() {
	// get URL to download from command args
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: ./s3move url s3-bucket-directory\n")
		fmt.Fprintf(os.Stderr, "	example) ./s3move https://golangcode.com/images/avatar.jpg public\n")
		os.Exit(1)
	}

	url := os.Args[1]
	directory := os.Args[2]

	conf := config.LoadConfiguration("./config/config.json")

	// create client
	client := grab.NewClient()
	//req, _ := grab.NewRequest(".", "https://s3.amazonaws.com/Clarifi-Releases/ExportedSupplierContent/MCTRAVEL/2019-02-21/HotelBeds/en-US/HotelBeds_en-US.zip")
	req, _ := grab.NewRequest(".", url)

	// start download
	fmt.Printf("Downloading %v...\n", req.URL())
	resp := client.Do(req)
	fmt.Printf("  %v\n", resp.HTTPResponse.Status)

	// start UI loop
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()

Loop:
	for {
		select {
		case <-t.C:
			fmt.Printf("  transferred %v / %v bytes (%.2f%%)\n",
				resp.BytesComplete(),
				resp.Size,
				100*resp.Progress())

		case <-resp.Done:
			// download is complete
			break Loop
		}
	}

	// check for errors
	if err := resp.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Download failed: %v\n", err)
		//remove file
		if resp.Filename != "" {
			os.Remove("./" + resp.Filename)
		}
		os.Exit(1)
	}

	fmt.Printf("Download saved to ./%v \n", resp.Filename)

	//upload to s3
	// Create a single AWS session (we can re use this if we're uploading many files)
	s, err := session.NewSession(&aws.Config{
		Region:      aws.String(conf.S3Region),
		Credentials: credentials.NewStaticCredentials(conf.AwsKey, conf.AwsSecret, ""),
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Uploading to S3\n")
	// Upload
	err = AddFileToS3(s, conf.S3Bucket, resp.Filename, directory)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Upload failed: %v\n", err)
		log.Fatal(err)
	} else {
		fmt.Printf("Upload completed\n")
	}

	//remove file
	os.Remove("./" + resp.Filename)
}

// AddFileToS3 will upload a single file to S3, it will require a pre-built aws session
// and will set file info like content type and encryption on the uploaded file.
func AddFileToS3(s *session.Session, bucket string, fileDir string, directory string) error {

	// Open the file for use
	file, err := os.Open(fileDir)
	if err != nil {
		return err
	}
	defer file.Close()

	// Get file size and read the file content into a buffer
	fileInfo, _ := file.Stat()
	var size int64 = fileInfo.Size()
	buffer := make([]byte, size)
	file.Read(buffer)

	// Config settings: this is where you choose the bucket, filename, content-type etc.
	// of the file you're uploading.
	_, err = s3.New(s).PutObject(&s3.PutObjectInput{
		Bucket:               aws.String(bucket),
		Key:                  aws.String(directory + "/" + fileDir),
		ACL:                  aws.String("public-read"),
		Body:                 bytes.NewReader(buffer),
		ContentLength:        aws.Int64(size),
		ContentType:          aws.String(http.DetectContentType(buffer)),
		ContentDisposition:   aws.String("attachment"),
		ServerSideEncryption: aws.String("AES256"),
	})
	return err
}
