package doc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	utils "roomres/utils"
)

type DocUploader struct {
	AuthToken    string
	ClientId     string
	ClientSecret string
	RefreshToken string
	RootFolderId string
}

const GENERATE_AUTH_TOKEN = "https://accounts.zoho.com/apiauthtoken/nb/create"
const REFRESH_TOKEN = "https://accounts.zoho.com/oauth/v2/token"
const UPLOAD_FILE = "https://www.zohoapis.com/workdrive/api/v1/upload"
const GET_FOLDERS = "https://www.zohoapis.com/workdrive/api/v1/files/%s/files"
const CREATE_FOLDER = "https://www.zohoapis.com/workdrive/api/v1/files"

func NewDocUploaderProvider(clientId, clientSecret, refreshToken, rootFolderId string) *DocUploader {

	docUploader := &DocUploader{
		ClientId:     clientId,
		ClientSecret: clientSecret,
		RefreshToken: refreshToken,
		RootFolderId: rootFolderId,
	}

	return docUploader
}

func (m *DocUploader) Init() {

}

func (m *DocUploader) RefreshAuthToken() error {
	url := fmt.Sprintf("%s?refresh_token=%s&client_id=%s&client_secret=%s&redirect_uri&grant_type=refresh_token",
		REFRESH_TOKEN,
		m.RefreshToken,
		m.ClientId,
		m.ClientSecret,
	)

	bd := &bytes.Buffer{}
	req, _ := http.NewRequest("POST", url, bd)

	client := http.Client{}
	res, err := client.Do(req)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return err
	}
	fmt.Println("body", string(body))

	authResponse := &AuthResponse{}
	err = json.Unmarshal(body, authResponse)
	if err != nil {
		return err
	}

	m.AuthToken = authResponse.AuthToken

	return nil
}

func (m *DocUploader) UploadDocument(folderName string, fileName string, fileBody []byte) error {
	//check validation
	if fileName == "" {
		return errors.New("Not found filename")
	}

	if len(fileBody) == 0 {
		return errors.New("No data")
	}

	folderid := m.RootFolderId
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

	url := fmt.Sprintf("%s", UPLOAD_FILE)

	bd := &bytes.Buffer{}
	writer := multipart.NewWriter(bd)
	writer.WriteField("filename", fileName)
	writer.WriteField("parent_id", folderid)
	part, err := writer.CreateFormFile("content", fileName)
	if err != nil {
		return err
	}
	_, err = io.Copy(part, strings.NewReader(string(fileBody)))
	writer.Close()

	req, _ := http.NewRequest("POST", url, bd)

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+m.AuthToken)

	client := http.Client{
		Timeout: 2 * time.Hour,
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

	for _, fileMeta := range uploadFileResponse.FileMetas {
		if fileMeta.FileAttribute != nil && fileMeta.FileAttribute.ResourceId != "" {
			return nil
		}
	}

	return errors.New("Failed to upload")
}

func (m *DocUploader) CheckOrCreateFolder(path string, folderid string) (string, error) {

	if strings.ToLower(path) == "roomresreportsnew" {

		return "69ybg8265d688e88e4df88bb54d0d100087fa", nil
	}

	getFolderUrl := fmt.Sprintf(GET_FOLDERS, folderid)
	httpClient := utils.NewIntegrationHttp(getFolderUrl, m.CreateHttpJsonHeaders())

	urlParameters := "?filter%5Btype%5D=folder"

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	//fmt.Println("R0", urlParameters, getFolderUrl)

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return "", httpResponse.Err
	}

	//fmt.Println("Response", string(httpResponse.ResponseBody))
	var searchResponse *GetFolderResult

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)
	if errResponse != nil {
		return "", errResponse
	}

	for _, folder := range searchResponse.Folders {
		fmt.Println("Folder Check ", folder.FolderAttribute.Name, strings.ToLower(strings.TrimSpace(folder.FolderAttribute.Name)), path)
		if strings.ToLower(strings.TrimSpace(folder.FolderAttribute.Name)) == strings.ToLower(path) {
			return folder.FolderID, nil
		}
	}

	httpClient = utils.NewIntegrationHttp(CREATE_FOLDER, m.CreateHttpJsonHeaders())
	//Not found so need to create
	bodyParameters := &CreateFolderRequest{
		FolderMeta: &FolderMeta{
			Type: "files",
			FolderAttribute: &FolderAttribute{
				ParentId: folderid,
				Name:     path,
			},
		},
	}

	requestBody, _ := json.Marshal(bodyParameters)
	httpResponse = httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	//fmt.Printf("R2 %s\n", string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return "", httpResponse.Err
	}

	var createFolderResponse *CreateFolderResponse

	errResponse = json.Unmarshal(httpResponse.ResponseBody, &createFolderResponse)
	if errResponse != nil {
		return "", errResponse
	}

	if createFolderResponse.Response.FolderAttribute != nil {
		fmt.Println("Created folder = %s\n", createFolderResponse.Response.FolderID,
			createFolderResponse.Response.FolderAttribute.Name, createFolderResponse.Response.FolderAttribute.Type)
	} else {
		fmt.Println("Created folder = %s\n", createFolderResponse.Response.FolderID)
	}

	return createFolderResponse.Response.FolderID, nil
}

func (m *DocUploader) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":  "application/x-www-form-urlencoded",
		"Authorization": "Bearer " + m.AuthToken,
	}
}

func (m *DocUploader) CreateHttpJsonHeaders() map[string]string {
	return map[string]string{
		"Authorization": "Bearer " + m.AuthToken,
		"Content-Type":  "application/json",
		"Accept":        "*/*",
	}
}
