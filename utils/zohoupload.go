package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"reflect"
	"strings"
	"time"
)

type DocUploader struct {
	AuthToken string
}

const GENERATE_AUTH_TOKEN = "https://accounts.zoho.com/apiauthtoken/nb/create"
const UPLOAD_FILE = "https://apidocs.zoho.com/files/v1/upload"
const GET_FOLDERS = "https://apidocs.zoho.com/files/v1/folders"
const CREATE_FOLDER = "https://apidocs.zoho.com/files/v1/folders/create"

func NewDocUploaderProvider(authtoken string) *DocUploader {
	docUploader := &DocUploader{
		AuthToken: authtoken,
	}
	// authtoken, _ := docUploader.GetAuthToken(conf.ZohoSetting.Email, conf.ZohoSetting.Password)
	// fmt.Printf("authtoken=%s\n", authtoken)

	return docUploader
}

func (m *DocUploader) Init() {

}

func (m *DocUploader) UploadDocument(folderName string, fileName string, fileBody []byte) error {
	//check validation
	if fileName == "" {
		return errors.New("Not found filename")
	}

	if len(fileBody) == 0 {
		return errors.New("No data")
	}

	folderid := ""
	if folderName != "" {
		//check folder paths and make sure if it exists
		paths := strings.Split(folderName, "/")

		for _, path := range paths {
			retFolderid, err := m.CheckOrCreateFolder(path, folderid)
			if err != nil {
				return err
			}
			folderid = retFolderid
		}
	}
	fmt.Printf("folderid = %s\n", folderid)

	return m.UploadFile(folderid, fileName, fileBody)
}

func (m *DocUploader) UploadFile(folderid string, fileName string, fileBody []byte) error {

	url := fmt.Sprintf("%s?authtoken=%s&scope=docsapi", UPLOAD_FILE, m.AuthToken)

	bd := &bytes.Buffer{}
	writer := multipart.NewWriter(bd)
	writer.WriteField("filename", fileName)
	writer.WriteField("fid", folderid)
	part, err := writer.CreateFormFile("content", "test3")
	if err != nil {
		return err
	}
	_, err = io.Copy(part, strings.NewReader(string(fileBody)))
	writer.Close()

	req, _ := http.NewRequest("POST", url, bd)

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := http.Client{
		Timeout: 300 * time.Second,
	}
	res, err := client.Do(req)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, _ := ioutil.ReadAll(res.Body)
	//fmt.Printf("response=%s\n", body)
	var uploadFileResponse *UploadFileResponse

	errResponse := json.Unmarshal(body, &uploadFileResponse)
	if errResponse != nil {
		return errResponse
	}

	for _, dataset := range uploadFileResponse.DataSets {
		keys := reflect.ValueOf(dataset).MapKeys()
		key := keys[0].String()
		if key == "message" {
			fmt.Printf("Result message=%s\n", dataset[key].(string))
			if dataset[key].(string) == "UPLOAD_SUCCESS" {
				return nil
			}
		}
	}

	return errors.New("Failed to upload")
}

func (m *DocUploader) CheckOrCreateFolder(path string, folderid string) (string, error) {
	httpClient := NewIntegrationHttp(GET_FOLDERS, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?authtoken=%s&scope=docsapi&folderid=%s", m.AuthToken, folderid)

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return "", httpResponse.Err
	}

	//fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var searchResponse *GetFolderResult

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)
	if errResponse != nil {
		return "", errResponse
	}

	for _, folder := range searchResponse.Folders {
		if strings.EqualFold(folder.FolderName, path) {
			return folder.FolderID, nil
		}
	}

	httpClient = NewIntegrationHttp(CREATE_FOLDER, m.CreateHttpHeaders())
	urlParameters = fmt.Sprintf("?authtoken=%s&scope=docsapi", m.AuthToken)
	//Not found so need to create
	bodyParameters := map[string]string{}
	bodyParameters["foldername"] = path
	if folderid != "" {
		bodyParameters["parentfolderid"] = folderid
	}

	httpResponse = httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        urlParameters,
			RequestBodySpecified: true,
			BodyParameters:       bodyParameters,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return "", httpResponse.Err
	}

	var createFolderResponse *CreateFolderResponse

	errResponse = json.Unmarshal(httpResponse.ResponseBody, &createFolderResponse)
	if errResponse != nil {
		return "", errResponse
	}

	fmt.Printf("Created folder\n")

	return createFolderResponse.Response.ResultData.FolderDetails.FolderDetail["folder_id"], nil
}

func (m *DocUploader) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
}

func (m *DocUploader) GetAuthToken(email string, passowrd string) (string, error) {
	httpClient := NewIntegrationHttp(GENERATE_AUTH_TOKEN, m.CreateHttpHeaders())

	bodyParameters := map[string]string{}
	bodyParameters["SCOPE"] = "ZohoPC/docsapi"
	bodyParameters["EMAIL_ID"] = email
	bodyParameters["PASSWORD"] = passowrd
	bodyParameters["DISPLAY_NAME"] = "ZOHODOCS"

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			BodyParameters:       bodyParameters,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return "", nil
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)

	mapData := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSuffix(string(httpResponse.ResponseBody), "\n"), "\n") {
		data := strings.Split(line, "=")
		if len(data) == 2 {
			mapData[data[0]] = data[1]
		}
	}

	if mapData["RESULT"] == "TRUE" {
		return mapData["AUTHTOKEN"], nil
	}

	return "", nil
}
