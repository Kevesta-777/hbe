package controller

import (
	"github.com/labstack/echo"
)

// func InitAdminRouter_OLD(app *echo.Echo, authKey string) {
// 	route := app.Group("/admins")

// 	route.POST("/login", func(c echo.Context) error {
// 		return NewAuthController(c, authKey).Login()
// 	})

// 	route.Use(middleware.JWT([]byte(authKey)))
// 	//users
// 	route.GET("/users", auth.AuthRequired(func(c echo.Context) error {
// 		return NewUserController(c).GetUsers()
// 	}))
// 	route.GET("/users/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewUserController(c).GetUser()
// 	}))
// 	route.POST("/users", auth.AuthRequired(func(c echo.Context) error {
// 		return NewUserController(c).CreateUser()
// 	}))
// 	route.PUT("/users/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewUserController(c).UpdateUser()
// 	}))
// 	route.DELETE("/users/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewUserController(c).DeleteUser()
// 	}))

// 	//agencies
// 	route.GET("/agencies", auth.AuthRequired(func(c echo.Context) error {
// 		return NewAgencyController(c, nil).GetAgencies()
// 	}))
// 	route.GET("/agencies/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewAgencyController(c, nil).GetAgency()
// 	}))
// 	route.POST("/agencies", auth.AuthRequired(func(c echo.Context) error {
// 		return NewAgencyController(c, nil).CreateAgency()
// 	}))
// 	route.PUT("/agencies/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewAgencyController(c, nil).UpdateAgency()
// 	}))
// 	route.DELETE("/agencies/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewAgencyController(c, nil).DeleteAgency()
// 	}))

// 	//reports
// 	route.GET("/reports", auth.AuthRequired(func(c echo.Context) error {
// 		return NewReportController(c).GetReports()
// 	}))
// 	route.GET("/reports/download/:name", auth.AuthRequired(func(c echo.Context) error {
// 		return NewReportController(c).DownloadReport()
// 	}))

// 	//hotels
// 	route.GET("/hotels", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotels()
// 	}))
// 	route.GET("/hotels/:providerId/:hotelId", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotelAll()
// 	}))
// 	route.GET("/hotels/:providerId/:hotelId/general", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotelGeneral()
// 	}))
// 	route.GET("/hotels/:providerId/:hotelId/descriptions", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotelDescriptions()
// 	}))
// 	route.GET("/hotels/:providerId/:hotelId/images", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotelImages()
// 	}))
// 	route.GET("/hotels/:providerId/:hotelId/rooms", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotelRooms()
// 	}))
// 	route.GET("/hotels/:providerId/:hotelId/facilities", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotelFacilities()
// 	}))
// 	route.GET("/hotels/:providerId/:hotelId/destinations", auth.AuthRequired(func(c echo.Context) error {
// 		return NewHotelController(c).GetHotelDestinations()
// 	}))

// 	//providers
// 	route.GET("/providers", auth.AuthRequired(func(c echo.Context) error {
// 		return NewProviderController(c).GetProviders()
// 	}))
// 	route.GET("/providers/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewProviderController(c).GetProvider()
// 	}))
// 	route.POST("/providers", auth.AuthRequired(func(c echo.Context) error {
// 		return NewProviderController(c).CreateProvider()
// 	}))
// 	route.PUT("/providers/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewProviderController(c).UpdateProvider()
// 	}))
// 	route.DELETE("/providers/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewProviderController(c).DeleteProvider()
// 	}))

// 	//activepropertylist
// 	route.GET("/activepropertylists", auth.AuthRequired(func(c echo.Context) error {
// 		return NewActivepropertylistController(c).GetActivepropertylists()
// 	}))
// 	route.GET("/activepropertylists/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewActivepropertylistController(c).GetActivepropertylist()
// 	}))
// 	route.POST("/activepropertylists", auth.AuthRequired(func(c echo.Context) error {
// 		return NewActivepropertylistController(c).CreateActivepropertylist()
// 	}))
// 	route.PUT("/activepropertylists/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewActivepropertylistController(c).UpdateActivepropertylist()
// 	}))
// 	route.DELETE("/activepropertylists/:id", auth.AuthRequired(func(c echo.Context) error {
// 		return NewActivepropertylistController(c).DeleteActivepropertylist()
// 	}))

// 	//clarifipropertymappings
// 	route.GET("/clarifipropertymappings/:clarifiId", auth.AuthRequired(func(c echo.Context) error {
// 		return NewClarifiPropertyMappingController(c).GetClarifiPropertyMappings()
// 	}))
// 	route.GET("/clarifipropertymappings/:providerId/:supplierId", auth.AuthRequired(func(c echo.Context) error {
// 		return NewClarifiPropertyMappingController(c).GetClarifiPropertyMapping()
// 	}))
// 	route.POST("/clarifipropertymappings", auth.AuthRequired(func(c echo.Context) error {
// 		return NewClarifiPropertyMappingController(c).CreateClarifiPropertyMapping()
// 	}))
// 	route.DELETE("/clarifipropertymappings/:clarifiId/:providerId", auth.AuthRequired(func(c echo.Context) error {
// 		return NewClarifiPropertyMappingController(c).DeleteClarifiPropertyMapping()
// 	}))
// }

func InitAuthRouter(app *echo.Echo, authKey string) {
	{
		//users
		app.POST("/login", func(c echo.Context) error {
			return NewAuthController(c, authKey).Login()
		})
	}
}
