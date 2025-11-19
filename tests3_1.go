package main

import (
	"crypto/md5"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"strings"
)

// Downloads an item from an S3 Bucket in the region configured in the shared config
// or AWS_REGION environment variable.
//
// Usage:
//    go run s3_download.go
func main() {
	h := md5.New()
	content := strings.NewReader("test test test ")
	content.WriteTo(h)

	// Initialize a session in us-west-2 that the SDK will use to load
	// credentials from the shared credentials file ~/.aws/credentials.
	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String("ap-southeast-2"),
		Credentials: credentials.NewSharedCredentials("", "roomres-s3"),
	},
	)

	if err != nil {
		panic(err)
	}

	fmt.Printf("1 \n")

	// Create an uploader with the session and default options
	uploader := s3manager.NewUploader(sess)

	// Upload input parameters
	upParams := &s3manager.UploadInput{
		Bucket:    aws.String("room-res-test"),
		Key:       aws.String("testKey"),
		Tagging:   aws.String("key1=value1&key2=value2"),
		Body:      strings.NewReader("test test test 1111"),
		GrantRead: aws.String("uri=http://acs.amazonaws.com/groups/global/AllUsers"),
	}

	// Perform an upload.
	result, err := uploader.Upload(upParams)

	fmt.Printf("%v \n", result)

	if err != nil {
		panic(err)
	}

}
