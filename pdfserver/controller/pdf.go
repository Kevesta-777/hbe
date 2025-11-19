package controller

import (
	"net/http"

	"roomres/pdfserver/action"
	. "roomres/pdfserver/model"

	"github.com/labstack/echo"
)

type PdfController struct {
	Context   echo.Context
	PdfAction *action.PdfAction
}

func NewPdfController(context echo.Context) *PdfController {
	return &PdfController{
		Context:   context,
		PdfAction: action.NewPdfAction(context),
	}
}

func (m *PdfController) HtmlToPdf() error {
	pdfRequest := &PdfRequest{}

	var err error
	var pdfResponse *PdfResponse

	if err = m.Context.Bind(pdfRequest); err != nil {
		return err
	}

	if pdfResponse, err = m.PdfAction.HtmlToPdf(pdfRequest); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Error processing Html")
	}

	return m.Context.JSON(http.StatusOK, pdfResponse)
}
