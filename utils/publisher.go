package utils

import (
	"bytes"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"io"
)

type PublisherSettings struct {
	Region string

	ConfigFileName string
	ConfigProfile  string
}

type IPublisher interface {
	PublishItem(folder, name string, data []byte)
}

type S3Publisher struct {
	PublisherSettings *PublisherSettings
}

func NewS3Publisher(publisherSettings *PublisherSettings) *S3Publisher {
	return &S3Publisher{PublisherSettings: publisherSettings}
}

//PublisherSettings{ Region:"ap-southeast-2", ConfigFileName : "", ConfigProfile:"roomres-s3" }
//bytes.NewReader(data)

func (m *S3Publisher) PublishItemData(folder, name string, data []byte) {
	m.PublishItem(folder, name, bytes.NewReader(data))
}

func (m *S3Publisher) PublishItem(folder, name string, reader io.Reader) {

	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String(m.PublisherSettings.Region),
		Credentials: credentials.NewSharedCredentials(m.PublisherSettings.ConfigFileName, m.PublisherSettings.ConfigProfile),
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
		Bucket:    aws.String(folder),
		Key:       aws.String(name),
		Body:      reader,
		GrantRead: aws.String("uri=http://acs.amazonaws.com/groups/global/AllUsers"),
	}

	// Perform an upload.
	result, err := uploader.Upload(upParams)

	fmt.Printf("%v \n", result)

	if err != nil {
		panic(err)
	}

}
