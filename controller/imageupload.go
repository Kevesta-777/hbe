package controller

import (
	"mime/multipart"
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type ImageUploadController struct {
	Context *rrcontext.Context

	ImageUploadAction *action.ImageUploadAction
}

func NewImageUploadController(context *rrcontext.Context) *ImageUploadController {
	return &ImageUploadController{
		Context:           context,
		ImageUploadAction: action.NewImageUploadAction(context),
	}
}

func (m *ImageUploadController) S3Sign(request *model.S3SignRequest) *JsonResponse {
	return &JsonResponse{
		Body:  m.ImageUploadAction.S3Sign(request),
		Error: nil,
	}
}

func (m *ImageUploadController) UploadFileToS3(url, fileType string, file multipart.File) *JsonResponse {
	err := m.ImageUploadAction.UploadFileToS3(url, fileType, file)
	if err == nil {
		return &JsonResponse{
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{
				Message: err.Error(),
			},
		}
	}
}

func (m *ImageUploadController) S3SignWithDS(request *model.S3SignWithDSRequest) *JsonResponse {
	return &JsonResponse{
		Body:  m.ImageUploadAction.S3SignWithDS(request),
		Error: nil,
	}
}

func (m *ImageUploadController) S3SignWithAgency(request *model.S3SignRequest, agencyId int) *JsonResponse {
	return &JsonResponse{
		Body:  m.ImageUploadAction.S3SignWithAgency(request, agencyId),
		Error: nil,
	}
}

func (m *ImageUploadController) SignS3WithoutAgency(request *model.S3SignWithoutAgencyRequest) *JsonResponse {
	return &JsonResponse{
		Body:  m.ImageUploadAction.SignS3WithoutAgency(request),
		Error: nil,
	}
}
