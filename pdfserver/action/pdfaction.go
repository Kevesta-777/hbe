package action

import (
	"log"
	"strings"

	. "roomres/pdfserver/model"

	wkhtmltopdf "github.com/SebastiaanKlippert/go-wkhtmltopdf"

	"github.com/labstack/echo"
)

type PdfAction struct {
	Context echo.Context
}

func NewPdfAction(context echo.Context) *PdfAction {
	return &PdfAction{
		Context: context,
	}
}

func (m *PdfAction) HtmlToPdf(pdfRequest *PdfRequest) (*PdfResponse, error) {

	//m.Context.Logger().Info(pdfRequest)

	pdfg, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		log.Fatal(err)
	}

	pdfg.Dpi.Set(300)
	pdfg.Orientation.Set(wkhtmltopdf.OrientationPortrait)
	pdfg.Grayscale.Set(false)
	pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)

	pdfg.AddPage(wkhtmltopdf.NewPageReader(strings.NewReader(pdfRequest.Html)))

	// Create PDF document in internal buffer
	err = pdfg.Create()
	if err != nil {
		return nil, err
	}

	return &PdfResponse{Pdf: pdfg.Bytes()}, nil
}
