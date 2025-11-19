package action

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"roomres/config"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/nfnt/resize"
)

type ImageUploadAction struct {
	Context *rrcontext.Context
}

func NewImageUploadAction(context *rrcontext.Context) *ImageUploadAction {
	return &ImageUploadAction{
		Context: context,
	}
}

func (m *ImageUploadAction) S3Sign(request *model.S3SignRequest) *model.S3SignResult {
	conf := config.LoadConfiguration("./config/config.json")
	agencyId := m.Context.Agency.Id
	BasedFolderPath := m.Context.Profile.GetVariableValueOrDefault(repository.BasedFolderPathEnum, "")

	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String(conf.S3Region),
		Credentials: credentials.NewStaticCredentials(conf.AwsKey, conf.AwsSecret, ""),
	})

	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	// Create S3 service client
	svc := s3.New(sess)

	fileKey := fmt.Sprintf("%s/%d/%s", BasedFolderPath, agencyId, request.FileName)

	req, _ := svc.PutObjectRequest(&s3.PutObjectInput{
		Bucket: &conf.S3Bucket,
		Key:    aws.String(fileKey),
		// ACL:    aws.String("public-read"),
		// ContentType: aws.String("image/jpg"),
	})
	urlStr, err := req.Presign(15 * time.Minute)

	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	return &model.S3SignResult{
		Error:      nil,
		URL:        urlStr,
		PreviewURL: "https://s3." + conf.S3Region + ".amazonaws.com/" + conf.S3Bucket + "/" + fileKey,
	}
}

func (m *ImageUploadAction) S3SignWithDS(request *model.S3SignWithDSRequest) *model.S3SignResult {

	conf := config.LoadConfiguration("./config/config.json")
	BasedFolderPath := m.Context.Profile.GetVariableValueOrDefault(repository.BasedFolderPathEnum, "")

	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String(conf.S3Region),
		Credentials: credentials.NewStaticCredentials(conf.AwsKey, conf.AwsSecret, ""),
	})

	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	// Create S3 service client
	svc := s3.New(sess)

	fileKey := fmt.Sprintf("%s/dscontent/%d/%s", BasedFolderPath, request.HotelId, fmt.Sprintf("r-%d-%s", request.RoomId, request.FileName))

	req, _ := svc.PutObjectRequest(&s3.PutObjectInput{
		Bucket: &conf.S3Bucket,
		Key:    aws.String(fileKey),
		// ACL:    aws.String("public-read"),
		// ContentType: aws.String("image/jpg"),
	})
	urlStr, err := req.Presign(15 * time.Minute)
	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	return &model.S3SignResult{
		Error:      nil,
		URL:        urlStr,
		PreviewURL: "https://s3." + conf.S3Region + ".amazonaws.com/" + conf.S3Bucket + "/" + fileKey,
	}
}

func (m *ImageUploadAction) S3SignWithAgency(request *model.S3SignRequest, agencyId int) *model.S3SignResult {
	conf := config.LoadConfiguration("./config/config.json")
	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String(conf.S3Region),
		Credentials: credentials.NewStaticCredentials(conf.AwsKey, conf.AwsSecret, ""),
	})

	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	// Create S3 service client
	svc := s3.New(sess)

	fileKey := fmt.Sprintf("%s/%d/%s", "logos", agencyId, request.FileName)

	req, _ := svc.PutObjectRequest(&s3.PutObjectInput{
		Bucket: &conf.S3Bucket,
		Key:    aws.String(fileKey),
	})
	urlStr, err := req.Presign(15 * time.Minute)

	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	return &model.S3SignResult{
		Error:      nil,
		URL:        urlStr,
		PreviewURL: "https://s3." + conf.S3Region + ".amazonaws.com/" + conf.S3Bucket + "/" + fileKey,
	}
}

func (m *ImageUploadAction) SignS3WithoutAgency(request *model.S3SignWithoutAgencyRequest) *model.S3SignResult {
	conf := config.LoadConfiguration("./config/config.json")
	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String(conf.S3Region),
		Credentials: credentials.NewStaticCredentials(conf.AwsKey, conf.AwsSecret, ""),
	})

	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	// Create S3 service client
	svc := s3.New(sess)

	fileKey := fmt.Sprintf("%s/%s", "logos", request.FileName)

	req, _ := svc.PutObjectRequest(&s3.PutObjectInput{
		Bucket: &conf.S3Bucket,
		Key:    aws.String(fileKey),
	})
	urlStr, err := req.Presign(15 * time.Minute)

	if err != nil {
		return &model.S3SignResult{
			Error: err,
		}
	}

	return &model.S3SignResult{
		Error:      nil,
		URL:        urlStr,
		PreviewURL: "https://s3." + conf.S3Region + ".amazonaws.com/" + conf.S3Bucket + "/" + fileKey,
	}
}

func (m *ImageUploadAction) UploadFileToS3(url, fileType string, file multipart.File) error {
	//resize
	originalImage, _, err := image.Decode(file)

	if err != nil {
		fmt.Println(err)
		return err
	}

	originalAR := float64(originalImage.Bounds().Dx()) / float64(originalImage.Bounds().Dy())
	var width uint = 600 //max width
	var height uint = uint(float64(width) / originalAR)

	if height > 447 { //max height
		height = 447
		width = uint(float64(height) * originalAR)
	}

	newImage := resize.Resize(width, height, originalImage, resize.Lanczos3)

	// Save the new image
	buf := new(bytes.Buffer)
	if fileType == "image/png" {
		err = png.Encode(buf, newImage)
	} else {
		err = jpeg.Encode(buf, newImage, &jpeg.Options{Quality: 75})
	}

	if err != nil {
		fmt.Println(err)
		return err
	}

	method := "PUT"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, buf)

	if err != nil {
		fmt.Println(err)
		return err
	}
	req.Header.Add("Content-Type", fileType)

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return err
	}
	fmt.Println(string(body))
	return nil
}
