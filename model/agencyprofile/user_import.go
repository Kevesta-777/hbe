package agencyprofile

import (
	"mime/multipart"
)

type UserImportRequest struct {
	AgencyId int
	File     *multipart.FileHeader
}

type UserImportResponse struct {
	Errors    []string `json:"errors"`
	Successes []string `json:"success"`
}
