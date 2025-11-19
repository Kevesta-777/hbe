package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"strings"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type ImageController struct {
	Context    echo.Context
	Controller *rrcontroller.ImageController
}

func NewImageController(context echo.Context, rrContext *rrcontext.Context) *ImageController {
	return &ImageController{
		Context:    context,
		Controller: rrcontroller.NewImageController(rrContext),
	}
}

func (m *ImageController) ProxyImage() error {

	imageUrl := strings.Trim(m.Context.QueryParam("originalUrl"), " ")

	fmt.Println("|", m.Context.QueryParam("originalUrl"), "|")
	fmt.Println("|", imageUrl, "|")

	response := m.Controller.ProxyImage(imageUrl)

	if response.Body != nil {

		contentType := response.Body.(*rrmodel.Image).Headers["Content-Type"]

		return m.Context.Blob(http.StatusOK, contentType, response.Body.(*rrmodel.Image).Body)
	} else {
		return m.Context.Blob(http.StatusOK, "", []byte{})
	}
}
