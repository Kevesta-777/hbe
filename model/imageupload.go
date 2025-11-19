package model

type S3SignRequest struct {
	FileName string `json:"fileName"`
	FileType string `json:"fileType"`
}

type UploadImageRequest struct {
	URL      string `json:"url"`
	FileType string `json:"fileType"`
}

type S3SignWithDSRequest struct {
	FileName string `json:"fileName"`
	FileType string `json:"fileType"`
	HotelId  int    `json:"hotelId"`
	RoomId   int    `json:"roomId"`
}

type S3SignWithoutAgencyRequest struct {
	FileName string `json:"fileName"`
}

type S3SignResult struct {
	URL        string `json:"url"`
	PreviewURL string `json:"previewUrl"`
	Error      error  `json:"error"`
}
