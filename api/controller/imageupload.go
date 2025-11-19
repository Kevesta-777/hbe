package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"strconv"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type ImageUploadController struct {
	Context    echo.Context
	Controller *rrcontroller.ImageUploadController
}

func NewImageUploadController(context echo.Context, rrContext *rrcontext.Context) *ImageUploadController {
	return &ImageUploadController{
		Context:    context,
		Controller: rrcontroller.NewImageUploadController(rrContext),
	}
}

func (m *ImageUploadController) SignS3() error {
	request := &rrmodel.S3SignRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.S3Sign(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ImageUploadController) UploadFileToS3() error {
	fileType := m.Context.FormValue("fileType")
	url := m.Context.FormValue("url")
	file, err := m.Context.FormFile("file")
	if err != nil {
		return err
	}
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	response := m.Controller.UploadFileToS3(url, fileType, src)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ImageUploadController) SignS3WithDS() error {
	request := &rrmodel.S3SignWithDSRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.S3SignWithDS(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ImageUploadController) SignS3WithAgency() error {
	request := &rrmodel.S3SignRequest{}
	agencyId, _ := strconv.Atoi(m.Context.Param("id"))

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.S3SignWithAgency(request, agencyId)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ImageUploadController) SignS3WithoutAgency() error {
	request := &rrmodel.S3SignWithoutAgencyRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SignS3WithoutAgency(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
