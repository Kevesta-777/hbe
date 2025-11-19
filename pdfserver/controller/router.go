package controller

import (
	"github.com/labstack/echo"
)

func InitOpenRouter(app *echo.Echo) {
	{
		//users
		app.POST("/htmltopdf", func(c echo.Context) error {
			return NewPdfController(c).HtmlToPdf()
		})
	}
}
