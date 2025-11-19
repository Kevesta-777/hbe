package controller

import (
	auth2 "roomres/action/auth"
	"roomres/model"
	"roomres/rrcontext"

	"roomres/api/controller/auth"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
)

func InitAdminRouter(app *echo.Echo, authKey string, authAction *auth2.AuthAction) {

	app.GET("/v2/fbinterquote", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetFbInterQuotePage()
	})

	app.POST("/v2/login", func(c echo.Context) error {
		return NewWebAuthController(c, GetRRContext(c, authAction)).Login(authKey)
	})

	app.POST("/v2/auth/activate", func(c echo.Context) error {
		return NewWebAuthController(c, GetRRContext(c, authAction)).ActivateUserAccount(authKey)
	})

	app.POST("/v2/auth/reset-email", func(c echo.Context) error {
		return NewWebAuthController(c, GetRRContext(c, authAction)).ResetPasswordEmail()
	})

	app.POST("/v2/auth/reset", func(c echo.Context) error {
		return NewWebAuthController(c, GetRRContext(c, authAction)).ResetPassword()
	})

	app.GET("/v2/ip/country", func(c echo.Context) error {
		return NewIpResolutionController(c, GetRRContext(c, authAction)).ResolveCountryByCloudFrontHeader()
	})

	app.POST("/v2/hbe/notification", func(c echo.Context) error {
		return NewHbeNotificationController(c, GetRRContext(c, authAction)).Receive()
	})

	app.POST("/v2/agencyprofile/check-agency-link", func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).CheckInviteLink()
	})

	app.POST("/v2/agencyprofile/check-agent-link", func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).CheckAgentInviteLink()
	})

	app.POST("/v2/agencyprofile/basicdata", func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).BasicData()
	})

	//MARKET SPECIFIC LOGIC
	app.POST("/v2/agencyprofile/register-au", func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).AgencyRegisterAu()
	})

	app.POST("/v2/agencyprofile/register-us", func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).AgencyRegisterUs()
	})

	app.POST("/v2/agencyprofile/register-nz", func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).AgencyRegisterNz()
	})
	app.POST("/v2/agencyprofile/register-nz", func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).AgencyRegisterIn()
	})
	app.POST("/v2/transaction/refund", func(c echo.Context) error {
		return NewTransactionController(c, GetRRContext(c, authAction)).Refund()
	})

	app.POST("/v2/gst-message-provider-hotel", func(c echo.Context) error {
		return NewGstController(c, GetRRContext(c, authAction)).GenerateGstMessageByProviderAndHotel()
	})

	app.POST("/v2/gst-message-booking", func(c echo.Context) error {
		return NewGstController(c, GetRRContext(c, authAction)).GenerateGstMessageByBooking()
	})
	app.POST("/v2/payment-methods", func(c echo.Context) error {
		return NewPaymentController(c, GetRRContext(c, authAction)).GetPaymentMethods()
	})

	app.POST("/v2/payable-invoice-groups", func(c echo.Context) error {
		return NewPayableInvoiceGroupController(c, GetRRContext(c, authAction)).List()
	})

	app.POST("/v2/agency-registration", func(c echo.Context) error {
		return NewLegacyPhpController(c, GetRRContext(c, authAction)).SendAgencyRegistration()
	})

	app.POST("/v2/agent-invite", func(c echo.Context) error {
		return NewLegacyPhpController(c, GetRRContext(c, authAction)).SendAgentInvite()
	})

	app.POST("/v2/agent-password-reset", func(c echo.Context) error {
		return NewLegacyPhpController(c, GetRRContext(c, authAction)).SendPasswordReset()
	})

	app.POST("/v2/booking-confirmation", func(c echo.Context) error {
		return NewLegacyPhpController(c, GetRRContext(c, authAction)).SendBookingConfirmation()
	})

	app.GET("/v2/image-proxy", func(c echo.Context) error {
		return NewImageController(c, GetRRContext(c, authAction)).ProxyImage()
	})

	app.POST("/v2/transfer-cancel-internal", func(c echo.Context) error {

		request := &model.TransferBookingCancelRequestInternal{}
		if err := c.Bind(request); err != nil {
			return err
		}

		return NewTransferController(c, GetRRContextForced(c, authAction, request.UserId)).CancelBookingInternal()
	})

	app.POST("/v2/itinerary/fetchCustomerQuote", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).FetchCustomerQuote()
	})
	app.POST("/v2/itinerary/likeCustomerQuote", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).LikeCustomerQuote()
	})
	app.POST("/v2/itinerary/customizeCloneQuote1", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CustomizeCloneQuote1()
	})
	app.POST("/v2/itinerary/customizeCloneQuote2", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CustomizeCloneQuote2()
	})
	app.POST("/v2/itinerary/customizeCloneQuoteErrorReport", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CustomizeCloneQuoteErrorReport()
	})
	app.POST("/v2/itinerary/voucherForCustomerFromQuote", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryVoucherFromQuote()
	})

	app.POST("/v2/itinerary/fetchAttractionQuote", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).FetchAttractionQuote()
	})

	app.POST("/v2/itinerary/fetchAttractionQuoteStep2", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).fetchAttractionQuoteStep2()
	})

	app.POST("/v2/itinerary/fetchAttractionQuoteStep3", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).fetchAttractionQuoteStep3()
	})

	app.POST("/v2/itinerary/fetchAttractionQuoteBookingConfirm", func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).fetchAttractionQuoteBookingConfirm()
	})

	app.POST("/v2/createStripeIndentPublic", func(c echo.Context) error {
		return NewStripeController(c, GetRRContext(c, authAction)).CreateStripeIndent()
	})

	route := app.Group("/v2")

	route.Use(middleware.JWT([]byte(authKey)))

	route.GET("/test/test", auth.AuthRequired(func(c echo.Context) error {
		return NewTestController(c, GetRRContext(c, authAction)).Test()
	}))

	route.GET("/test/email", auth.AuthRequired(func(c echo.Context) error {
		return NewTestController(c, GetRRContext(c, authAction)).TestEmail()
	}))

	route.GET("/test/transferemail", auth.AuthRequired(func(c echo.Context) error {
		return NewTestController(c, GetRRContext(c, authAction)).TestTransferEmail()
	}))

	route.POST("/hotel/search", auth.AuthRequired(func(c echo.Context) error {
		return NewSearchController(c, GetRRContext(c, authAction)).Search()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)

	route.POST("/hotel-proxy/search", auth.AuthRequired(func(c echo.Context) error {
		return NewSearchController(c, GetRRContext(c, authAction)).Search()
	}))

	route.POST("/hotel/details", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetHotelDetail()
	}))

	route.POST("/hotel/details/content", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetHotelDetailContent()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/hotel/details/rooms", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetHotelDetailRooms()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)

	route.POST("/hotel/roomcxlpolicy", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetRoomCxlPolicy()
	}))

	route.POST("/hotel/detailsForBooking", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetHotelDetailForBooking()
	}))
	route.POST("/hotel/details/additional", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetInventory()
	}))
	route.POST("/user/settings/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetUserSetting()
	}))
	route.POST("/agent/:id/payment-methods", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetPaymentMethods()
	}))

	route.POST("/agent/:id/creditlimit", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetCreditLimitInfo()
	}))

	route.POST("/list/countries-residency", auth.AuthRequired(func(c echo.Context) error {
		return NewHotelDetailController(c, GetRRContext(c, authAction)).GetCountryList()
	}))

	route.POST("/autocomplete/getdestinations", auth.AuthRequired(func(c echo.Context) error {
		return NewAutocompleteController(c, GetRRContext(c, authAction)).GetDestinationAutosuggestions()
	}))

	route.POST("/autocomplete/gethotels", auth.AuthRequired(func(c echo.Context) error {
		return NewAutocompleteController(c, GetRRContext(c, authAction)).GetHotelAutosuggestions()
	}))

	route.POST("/autocomplete/getIdByHotelId", auth.AuthRequired(func(c echo.Context) error {
		return NewAutocompleteController(c, GetRRContext(c, authAction)).GetIdByHotelId()
	}))

	route.POST("/booking/bookingreport", auth.AuthRequired(func(c echo.Context) error {
		return NewBookingController(c, GetRRContext(c, authAction)).GenerateBookingReport()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)

	route.POST("/booking/bookingreport/download", auth.AuthRequired(func(c echo.Context) error {
		return NewBookingController(c, GetRRContext(c, authAction)).GenerateBookingReportDownload()
	}))

	route.POST("/booking/change", auth.AuthRequired(func(c echo.Context) error {
		return NewBookingController(c, GetRRContext(c, authAction)).ChangeBooking()
	}))

	route.POST("/dashboard/get", auth.AuthRequired(func(c echo.Context) error {
		return NewDashboardController(c, GetRRContext(c, authAction)).GetDashboardInfo()
	}))

	route.POST("/dashboard/getContentBlock", auth.AuthRequired(func(c echo.Context) error {
		return NewDashboardController(c, GetRRContext(c, authAction)).GetContentBlock()
	}))

	route.POST("/usereventtrack/new", auth.AuthRequired(func(c echo.Context) error {
		return NewUserEventTrackerController(c, GetRRContext(c, authAction)).CreateUserEventTrack()
	}))

	route.POST("/loyalty/getuserinfo", auth.AuthRequired(func(c echo.Context) error {
		return NewLoyaltyController(c, GetRRContext(c, authAction)).GetUserLoyaltyInfo()
	}))

	route.POST("/merch/getmerchpage", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).GetMerchpage()
	}))

	route.POST("/dshotel/getrooms", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).GetRooms()
	}))

	route.POST("/dshotel/batchupdate", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).BatchUpdate()
	}))

	route.POST("/dshotel/directbookings", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).GetBookings()
	}))

	route.POST("/dshotel/updatehcn", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).UpdateHcn()
	}))

	route.POST("/dshotel/rooms", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).CreateUpdateRoom()
	}))

	route.POST("/dshotel/roomdetails", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).GetRoomDetail()
	}))

	route.POST("/dshotel/monthlist", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).GetMonthList()
	}))

	route.POST("/dshotel/exportDsExcel", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).ExportDsExcel()
	}))

	route.POST("/dshotel/exportConfirmedBookings", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).ExportConfirmedBookings()
	}))

	route.POST("/dshotel/updaterate", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).UpdateRate()
	}))

	route.POST("/dshotel/hotels", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).GetDsHotels()
	}))

	route.POST("/dshotel/hotelbyid/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewDsHotelController(c, GetRRContext(c, authAction)).GetDsHotel()
	}))

	route.POST("/loyalty/gethotelinfo", auth.AuthRequired(func(c echo.Context) error {
		return NewLoyaltyController(c, GetRRContext(c, authAction)).GetHotelLoyaltyInfo()
	}))

	route.POST("/loyalty/getloyaltydashboard", auth.AuthRequired(func(c echo.Context) error {
		return NewLoyaltyController(c, GetRRContext(c, authAction)).GetLoyaltyDashboard()
	}))

	route.POST("/loyalty/getloyaltydashboard/bylimit", auth.AuthRequired(func(c echo.Context) error {
		return NewLoyaltyController(c, GetRRContext(c, authAction)).GetLoyaltyDashboardByLimit()
	}))

	route.POST("/loyalty/preservebookingscope", auth.AuthRequired(func(c echo.Context) error {
		return NewLoyaltyController(c, GetRRContext(c, authAction)).PreserveBookingScope()
	}))

	route.POST("/transaction/chargesinglebooking", auth.AuthRequired(func(c echo.Context) error {
		return NewTransactionController(c, GetRRContext(c, authAction)).ChargeSingleBooking()
	}))

	route.POST("/transaction/activatetransaction", auth.AuthRequired(func(c echo.Context) error {
		return NewTransactionController(c, GetRRContext(c, authAction)).ActivateTransaction()
	}))

	route.POST("/itinerary/create", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItinerary()
	}))

	route.POST("/itinerary/createHotelPayBooking", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateHotelPayBooking()
	}))
	route.POST("/itinerary/logPriceChange", auth.AuthRequired(func(c echo.Context) error {
		return NewPriceChangeLogController(c, GetRRContext(c, authAction)).LogPriceChange()
	}))

	route.POST("/itinerary/createhold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItineraryHold()
	}))

	route.POST("/itinerary/createandconfirm", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryCreateAndConfirm()
	}))

	route.POST("/itinerary/createdeferred", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItineraryDefer()
	}))

	route.POST("/itinerary/add", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).AddBookingToItinerary()
	}))

	route.POST("/itinerary/addhold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).AddBookingHoldToItinerary()
	}))

	route.POST("/itinerary/refresh", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).RefreshItinerary()
	}))

	route.POST("/itinerary/get", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetItinerary()
	}))

	route.POST("/itinerary/getDefaultQuota", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetItineraryDefaultQuota()
	}))

	route.POST("/itinerary/getSimple", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetItinerarySimple()
	}))

	route.POST("/itinerary/getconfirmed", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetConfirmedItinerary()
	}))

	route.POST("/itinerary/getforclone", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetItineraryForClone()
	}))

	route.POST("/itinerary/clonePreRequest", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CloneItineraryPreRequest()
	}))

	route.POST("/itinerary/cloneStep1Open", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryCloneStep1Open()
	}))

	route.POST("/itinerary/cloneStep1Confirm", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryCloneStep1Confirm()
	}))

	route.POST("/itinerary/cloneStep2Open", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryCloneStep2Open()
	}))

	route.POST("/itinerary/cloneStep2Confirm", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryCloneStep2Confirm()
	}))

	route.POST("/itinerary/cloneComplete", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CloneItineraryComplete()
	}))

	route.POST("/itinerary/customerQuoteStep1Open", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CustomerQuoteStep1Open()
	}))

	route.POST("/itinerary/customerQuoteStep1Confirm", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CustomerQuoteStep1Confirm()
	}))
	route.POST("/itinerary/getCustomerQuoteWithItinerary", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetCustomerQuoteWithItinerary()
	}))

	route.POST("/itinerary/createDefaultQuote", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItineraryDefaultQuota()
	}))
	route.POST("/itinerary/updateCustomerQuote", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).UpdateCustomerQuote()
	}))

	route.POST("/itinerary/getItineraryCloneUnavailbleInformation", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetItineraryCloneUnavailbleInformation()
	}))

	route.POST("/itinerary/clone", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CloneItinerary()
	}))

	route.POST("/itinerary/createTemplateItinerary", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateTemplateItinerary()
	}))

	route.POST("/itinerary/finalizeTemplateItinerary", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).FinalizeTemplateItinerary()
	}))
	route.POST("/itinerary/checkTemplateName", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CheckTemplateName()
	}))

	route.POST("/itinerary/booking/delete", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).DeleteItineraryBooking()
	}))

	route.POST("/itinerary/booking/cancel", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CancelItineraryBooking()
	}))

	route.POST("/itinerary/confirm", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ConfirmItinerary()
	}))

	route.POST("/itinerary/finalizehold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).FinalizeItineraryHold()
	}))

	route.POST("/itinerary/hold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).HoldItinerary()
	}))

	route.POST("/itinerary/defer", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).DeferItinerary()
	}))

	route.POST("/itinerary/search", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SearchItineraries()
	}))

	route.POST("/itinerary/searchItineriesTemplates", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SearchItinerariesTemplates()
	}))

	route.POST("/itinerary/searchFilters", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SearchFilters()
	}))

	route.POST("/itinerary/searchTemplates", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SearchTemplates()
	}))

	route.POST("/itinerary/searchTemplatesDraft", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SearchTemplatesDraft()
	}))

	route.POST("/itinerary/searchGlobalTemplates", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SearchGlobalTemplates()
	}))

	route.POST("/itinerary/getAgencyLogos", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).GetAgencyLogos()
	}))

	route.POST("/itinerary/change", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ChangeItinerary()
	}))

	route.POST("/itinerary/delete", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).DeleteItinerary()
	}))
	route.POST("/itinerary/deleteTemplate", auth.AuthRequired(func(c echo.Context) error {
		//Endpoint disabled, as page no longer exists. Template deletion is done with /itinerary/delete instead
		return NewItineraryController(c, GetRRContext(c, authAction)).DeleteItineraryTemplate()
	}))
	route.POST("/itinerary/voucher", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryVoucher()
	}))
	route.POST("/itinerary/booking/sendSpecialrequest", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SendSpecialrequest()
	}))

	route.POST("/itinerary/booking/sendSpecialrequestWithOption", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).SendSpecialrequestWithOption()
	}))

	route.POST("/itinerary/fetchCustomerQuotes", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).FetchCustomerQuotes()
	}))

	route.POST("/itinerary/changeQuota", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ChangeQuota()
	}))

	route.POST("/itinerary/updateBookingGuestTotalPrice", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).UpdateGuestTotalPrice()
	}))

	//transfer booking
	route.POST("/itinerary/createtransfer", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateTransferItinerary()
	}))

	route.POST("/itinerary/createtransferhold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItineraryTransferHold()
	}))

	route.POST("/itinerary/addtransfer", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).AddTransferBookingToItinerary()
	}))
	route.POST("/itinerary/updateTransfer", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).UpdateTransferItinerary()
	}))

	route.POST("/itinerary/transfer/delete", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).DeleteItineraryTransfer()
	}))
	route.POST("/itinerary/transferCancel", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CancelTransfer()
	}))
	route.POST("/itinerary/transferDelete", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).DeleteTransfer()
	}))
	//attraction booking
	route.POST("/itinerary/createAttraction", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateAttractionItinerary()
	}))
	route.POST("/itinerary/createAttractionHold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItineraryAttractionHold()
	}))
	route.POST("/itinerary/addAttraction", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).AddAttractionBookingToItinerary()
	}))
	route.POST("/itinerary/updateAttraction", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).UpdateAttractionItinerary()
	}))

	// route.POST("/itinerary/attraction/delete", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewItineraryController(c, GetRRContext(c, authAction)).DeleteItineraryAttraction()
	// }))

	route.POST("/itinerary/attractionCancel", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CancelAttraction()
	}))
	route.POST("/itinerary/attractionDelete", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).DeleteAttraction()
	}))
	route.POST("/itinerary/upsellAttraction", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).UpsellAttractionItinerary()
	}))
	route.POST("/itinerary/cancelUpsellAttraction", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CancelUpsellAttractionItinerary()
	}))

	route.POST("/itinerary/booking/cancellation-request", auth.AuthRequired(func(c echo.Context) error {
		return NewBookingController(c, GetRRContext(c, authAction)).AgentBookingCancelRequest()
	}))
	route.POST("/itinerary/voucherForCustomer", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryVoucherForCustomer()
	}))

	//transfer apis
	route.POST("/transfer/destinations", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).SearchDestinations()
	}))

	route.POST("/transfer/search", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).SearchTransfer()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)

	route.POST("/transfer/getAllRoutes", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).GetAllRoutes()
	}))
	route.POST("/transfer/cancelBooking", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).CancelBooking()
	}))
	route.POST("/transfer/getBooking", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).GetBooking()
	}))
	route.POST("/transfer/updateBooking", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).UpdateBooking()
	}))
	route.POST("/transfer/getAllCountries", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).GetAllCountries()
	}))

	route.POST("/mfa/sendcode", auth.AuthRequired(func(c echo.Context) error {
		return NewMfaController(c, GetRRContext(c, authAction)).SendCode()
	}))

	route.POST("/mfa/submitcode", auth.AuthRequired(func(c echo.Context) error {
		return NewMfaController(c, GetRRContext(c, authAction)).SubmitCode()
	}))

	route.POST("/transfer/getAirportsByCountry", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).GetAirportsByCountry()
	}))
	route.POST("/transfer/getAirport", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).GetAirport()
	}))
	route.POST("/transfer/getPickupLocations", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).GetPickupLocations()
	}))
	route.POST("/transfer/getDropoffLocations", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).GetDropoffLocations()
	}))
	route.POST("/transfer/makeCoupon", auth.AuthRequired(func(c echo.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).MakeCoupon()
	}))

	// pendo api
	route.POST("/pendo/checkUserTracking", auth.AuthRequired(func(c echo.Context) error {
		return NewPendoController(c, GetRRContext(c, authAction)).CheckUserTracking()
	}))

	//attraction apis
	route.POST("/attraction/destinations", auth.AuthRequired(func(c echo.Context) error {
		return NewAttractionController(c, GetRRContext(c, authAction)).SearchDestinations()
	}))
	route.POST("/attraction/autocompletenames", auth.AuthRequired(func(c echo.Context) error {
		return NewAttractionController(c, GetRRContext(c, authAction)).SearchNames()
	}))

	route.POST("/attraction/search", auth.AuthRequired(func(c echo.Context) error {
		return NewAttractionController(c, GetRRContext(c, authAction)).SearchAttraction()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)

	route.POST("/attraction/detail", auth.AuthRequired(func(c echo.Context) error {
		return NewAttractionController(c, GetRRContext(c, authAction)).GetDetail()
	}))
	route.POST("/attraction/getSegments", auth.AuthRequired(func(c echo.Context) error {
		return NewAttractionController(c, GetRRContext(c, authAction)).GetSegments()
	}))

	//carrental apis
	route.POST("/carrental/destinations", auth.AuthRequired(func(c echo.Context) error {
		return NewCarRentalController(c, GetRRContext(c, authAction)).SearchDestinations()
	}))
	route.POST("/carrental/getLocation", auth.AuthRequired(func(c echo.Context) error {
		return NewCarRentalController(c, GetRRContext(c, authAction)).GetLocation()
	}))
	// route.POST("/carrental/autocompletenames", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewCarRentalController(c, GetRRContext(c, authAction)).SearchNames()
	// }))
	route.POST("/carrental/search", auth.AuthRequired(func(c echo.Context) error {
		return NewCarRentalController(c, GetRRContext(c, authAction)).SearchCarRental()
	}))
	route.POST("/carrental/rateRule", auth.AuthRequired(func(c echo.Context) error {
		return NewCarRentalController(c, GetRRContext(c, authAction)).RateRule()
	}))
	route.POST("/itinerary/createCarRental", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateCarRentalItinerary()
	}))
	route.POST("/itinerary/createCarRentalHold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItineraryCarRentalHold()
	}))
	route.POST("/itinerary/addCarRental", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).AddCarRentalBookingToItinerary()
	}))

	route.POST("/itinerary/carrentalCancel", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CancelCarRental()
	}))
	route.POST("/itinerary/carrentalDelete", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).DeleteCarRental()
	}))

	// route.POST("/carrental/updateCarRental", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewItineraryController(c, GetRRContext(c, authAction)).UpdateCarRentalItinerary()
	// }))

	//multi tour
	route.POST("/multitour/search", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).SearchMultiTour()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/multitour/getTopRecommended", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetTopRecommended()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/multitour/detail", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetDetail()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/multitour/getPrice", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetPrice()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/multitour/detail/availabilities", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetAvailabilities()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/multitour/prepareBooking", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).PrepareBooking()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/multitour/getCartDetail", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetCartDetail()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	route.POST("/multitour/getDestinations", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetDestinations()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	// route.POST("/multitour/detail/:id/reserveAndPay", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewMultiTourController(c, GetRRContext(c, authAction)).ReserveAndPayBooking()
	// }))
	// route.POST("/multitour/detail/:id/confirm", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewMultiTourController(c, GetRRContext(c, authAction)).ConfirmBooking()
	// }))
	route.GET("/multitour/detail/:id/pickupPlaces", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).PickupPlaces()
	}),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)
	// route.GET("/multitour/detail/:sessionId", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewMultiTourController(c, GetRRContext(c, authAction)).GetCart()
	// }))
	// route.POST("/multitour/detail/:sessionId/activity", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewMultiTourController(c, GetRRContext(c, authAction)).CartAddActivity()
	// }))
	route.GET("/multitour/shopping-cart/options/:sessionId", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetCheckoutOptions()
	}))
	// route.POST("/multitour/detail/submit", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewMultiTourController(c, GetRRContext(c, authAction)).CheckoutSubmit()
	// }))
	// route.POST("/multitour/detail/cancel-booking/:confirmationCode", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewMultiTourController(c, GetRRContext(c, authAction)).CancelBooking()
	// }))
	route.GET("/multitour/booking/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewMultiTourController(c, GetRRContext(c, authAction)).GetBookingStatus()
	}))

	route.POST("/itinerary/createMultiTour", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateMultiTourItinerary()
	}))
	route.POST("/itinerary/createMultiTourHold", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).CreateItineraryMultiTourHold()
	}))
	route.POST("/itinerary/addMultiTour", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).AddMultiTourBookingToItinerary()
	}))
	route.POST("/itinerary/updateMultitour", auth.AuthRequired(func(c echo.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).UpdateMultitourItinerary()
	}))

	//agent api
	// /agent/get  - it is not used  - to be removed later
	route.POST("/agent/get", auth.AuthRequired(func(c echo.Context) error {
		return NewAgentController(c, GetRRContext(c, authAction)).GetAgent()
	}))
	// /agent/update  - it is not used  - to be removed later
	route.POST("/agent/update", auth.AuthRequired(func(c echo.Context) error {
		return NewAgentController(c, GetRRContext(c, authAction)).UpdateAgent()
	}))
	route.POST("/agent/extendprofile/add", auth.AuthRequired(func(c echo.Context) error {
		return NewAgentExtendProfileController(c, GetRRContext(c, authAction)).AddAgentExtendProfile()
	}))
	route.POST("/agent/extendprofile/get", auth.AuthRequired(func(c echo.Context) error {
		return NewAgentExtendProfileController(c, GetRRContext(c, authAction)).GetAgentExtendProfile()
	}))
	route.POST("/agent/extendprofile/listState", auth.AuthRequired(func(c echo.Context) error {
		return NewAgentExtendProfileController(c, GetRRContext(c, authAction)).ListState()
	}))

	// agency profile api
	route.POST("/agencyprofile/user/settings", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetUserSettings()
	}))
	route.POST("/agencyprofile/user/residencycountries", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetResidencyCountries()
	}))
	route.POST("/agencyprofile/user/view", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetUserView()
	}))
	route.POST("/agencyprofile/user/register", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).RegisterUser()
	}))
	route.POST("/agencyprofile/user/:agencyId/import", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).ImportUsers()
	}))
	route.POST("/agencyprofile/user/update", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).UpdateUser()
	}))
	route.POST("/agencyprofile/agency/view", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetAgencyInfoView()
	}))
	route.POST("/agencyprofile/agency/update", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).UpdateAgencyInfo()
	}))
	route.POST("/agencyprofile/agency/invite-info", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetAgencyInviteInfo()
	}))
	route.POST("/agencyprofile/agents-payment", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetAgencyAgentsForPayment()
	}))
	route.POST("/agencyprofile/payment-methods", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetAgencyPaymentMethods()
	}))
	route.POST("/agencyprofile/payment-methods/add", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).CreateAgencyPaymentMethod()
	}))
	route.POST("/agencyprofile/payment-methods/rename", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).RenameAgencyPaymentMethod()
	}))
	route.POST("/agencyprofile/payment-methods/disable", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).DisableAgencyPaymentMethod()
	}))
	route.POST("/agencyprofile/payment-methods/permission-change", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).ChangePaymentMethodUserPermission()
	}))
	route.POST("/agencyprofile/gen-invite-link", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GenerateAgencyInviteLink()
	}))
	route.POST("/agencyprofile/bank-account", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetAgencyBankAccount()
	}))
	route.POST("/agencyprofile/bank-account/update", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).UpdateAgencyBankAccount()
	}))
	route.POST("/agencyprofile/w9", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetAgencyW9()
	}))
	route.POST("/agencyprofile/w9/update", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).UpdateAgencyW9()
	}))
	route.POST("/agencyprofile/users/search", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).SearchUsersRequest()
	}))
	route.POST("/agencyprofile/users/search/download", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).SearchUsersDownloadRequest()
	}))
	route.POST("/agencyprofile/users/deactivate", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).DeactivateUser()
	}))
	route.POST("/agencyprofile/users/activate", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).ActivateUser()
	}))
	route.POST("/agencyprofile/users/savedsearches", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).GetUserSavedSearches()
	}))
	route.POST("/agencyprofile/users/savedsearches/remove", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).RemoveUserSavedSearch()
	}))
	route.POST("/agencyprofile/users/savedsearches/create", auth.AuthRequired(func(c echo.Context) error {
		return NewAgencyProfileController(c, GetRRContext(c, authAction)).CreateUserSavedSearch()
	}))

	route.POST("/signS3", auth.AuthRequired(func(c echo.Context) error {
		return NewImageUploadController(c, GetRRContext(c, authAction)).SignS3()
	}))

	route.POST("/signS3WithDS", auth.AuthRequired(func(c echo.Context) error {
		return NewImageUploadController(c, GetRRContext(c, authAction)).SignS3WithDS()
	}))

	route.POST("/uploadFileToS3", auth.AuthRequired(func(c echo.Context) error {
		return NewImageUploadController(c, GetRRContext(c, authAction)).UploadFileToS3()
	}))

	route.POST("/createStripeIndent", auth.AuthRequired(func(c echo.Context) error {
		return NewStripeController(c, GetRRContext(c, authAction)).CreateStripeIndent()
	}))

	route = app.Group("/v2/admins")

	route.POST("/login", func(c echo.Context) error {
		return NewAuthController(c, authKey).Login()
	})

	route.Use(middleware.JWT([]byte(authKey)))

	//users
	route.POST("/users/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).GetUsers()
	}, authAction, GetRRContext))
	route.POST("/users/byfilter", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).GetUsersByFilter()
	}, authAction, GetRRContext))
	route.POST("/users/byagency", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).GetAgencyUsers()
	}, authAction, GetRRContext))
	route.POST("/users/byagency_withadmin", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).GetAgencyUsersWithAdmin()
	}, authAction, GetRRContext))
	route.POST("/users/create-payment-link", func(c echo.Context) error {
		return NewUserController(c, GetRRContext(c, authAction)).GeneratePaymentLink()
	})
	route.GET("/users/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).GetUser()
	}, authAction, GetRRContext))
	route.POST("/users", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).CreateUser()
	}, authAction, GetRRContext))

	route.POST("/merchpageslist", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).GetMerchpageList()
	}))

	route.POST("/merchpages", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).CreateMerchpage()
	}))

	route.POST("/merchpages/getbyid/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).GetMerchpageById()
	}))

	route.POST("/merchpages/getbyguid/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).GetMerchpageByGuid()
	}))

	route.DELETE("/merchpages/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewMerchpageController(c, rrContext).DeleteMerchpage()
	}, authAction, GetRRContext))

	route.POST("/searchmerchhotels", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).SearchMerchHotels()
	}))

	route.POST("/searchmerchhotelsWithAddress", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).SearchMerchHotelsWithAddress()
	}))

	route.POST("/searchAttractions", auth.AuthRequired(func(c echo.Context) error {
		return NewMerchpageController(c, GetRRContext(c, authAction)).SearchAttractions()
	}))

	route.PUT("/users/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).UpdateUser()
	}, authAction, GetRRContext))
	route.PUT("/users/role/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).UpdateUserRole()
	}, authAction, GetRRContext))
	route.POST("/users/dup", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).UpdateDup()
	}, authAction, GetRRContext))

	route.POST("/users/updateEmail", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).UpdateEmail()
	}, authAction, GetRRContext))

	route.POST("/users/updatePassword", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).UpdatePassword()
	}, authAction, GetRRContext))

	route.POST("/users/sendEmailUpdateMfa", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).SendEmailUpdateActionMfa()
	}, authAction, GetRRContext))

	route.DELETE("/users/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).DeleteUser()
	}, authAction, GetRRContext))
	route.POST("/users/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).DownloadUserReport()
	}, authAction, GetRRContext))
	route.POST("/users/getloyalty", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminLoyaltyController(c, rrContext).GetLoyaltyReport()
	}, authAction, GetRRContext))
	route.POST("/users/loyaltyreport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminLoyaltyController(c, rrContext).ListLoyaltyReport()
	}, authAction, GetRRContext))
	route.POST("/users/loyalty/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).DownloadLoyaltyReport()
	}, authAction, GetRRContext))
	route.POST("/users/get_matrix", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).GetMatrix()
	}, authAction, GetRRContext))

	// search rules
	route.POST("/searchrules/getlist", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSearchRulesController(c, rrContext).GetList()
	}, authAction, GetRRContext))
	route.POST("/searchrules/createSearchRule", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSearchRulesController(c, rrContext).CreateRule()
	}, authAction, GetRRContext))

	route.POST("/searchrules/updateSearchRule", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSearchRulesController(c, rrContext).UpdateRule()
	}, authAction, GetRRContext))

	route.POST("/searchrules/getcountries", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSearchRulesController(c, rrContext).GetCountries()
	}, authAction, GetRRContext))

	// user_sale_tier
	route.POST("/users/user_sale_tier/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).ListUserSaleTier()
	}, authAction, GetRRContext))
	route.POST("/users/user_sale_tier/update", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).UpdateUserSaleTier()
	}, authAction, GetRRContext))

	// loyalty earning report
	route.POST("/loyalty_earning/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminLoyaltyController(c, rrContext).ListLoyaltyEarning()
	}, authAction, GetRRContext))
	route.POST("/loyalty_earning/add", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminLoyaltyController(c, rrContext).CreateLoyaltyEarning()
	}, authAction, GetRRContext))
	route.PUT("/loyalty_earning/update", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminLoyaltyController(c, rrContext).UpdateLoyaltyEarning()
	}, authAction, GetRRContext))

	route.POST("/users/sendPasswordResetEmail", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewUserController(c, rrContext).SendPasswordResetEmail()
	}, authAction, GetRRContext))

	//profiles
	route.POST("/profiles/all", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProfileController(c, rrContext).GetAllProfiles()
	}, authAction, GetRRContext))

	//agencies
	route.POST("/agencies/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAgencies()
	}, authAction, GetRRContext))

	route.POST("/agencies/all", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAllAgencies()
	}, authAction, GetRRContext),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)

	route.POST("/agencies/byrequest", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAgenciesByRequest()
	}, authAction, GetRRContext))
	route.GET("/agencies/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAgency()
	}, authAction, GetRRContext))
	route.GET("/agencies/poa_data/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAgencyPoaData()
	}, authAction, GetRRContext))
	route.PUT("/agencies/poa_data/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).SaveAgencyPoaData()
	}, authAction, GetRRContext))
	route.POST("/agencies/poa_data/sendPdfInvoice", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewPayableInvoiceGroupController(c, rrContext).SendPdfInvoice()
	}, authAction, GetRRContext))
	route.POST("/agencies", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).CreateAgency()
	}, authAction, GetRRContext))
	route.PUT("/agencies/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgency()
	}, authAction, GetRRContext))
	route.PUT("/agencies/paymentSetting/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgencyPayment()
	}, authAction, GetRRContext))
	route.PUT("/agencies/operationSetting/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgencyOperationSetting()
	}, authAction, GetRRContext))
	route.PUT("/agencies/paymentDetail/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgencyPaymentDetail()
	}, authAction, GetRRContext))
	route.POST("/agencies/getcreditreports", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetCreditLimitReport()
	}, authAction, GetRRContext))
	route.POST("/agencies/generatereports", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GenerateReports()
	}, authAction, GetRRContext))
	route.PUT("/agencies/notes/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgencyNotes()
	}, authAction, GetRRContext))
	route.PUT("/agencies/:id/updateLogos", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgencyLogoLibrary()
	}, authAction, GetRRContext))
	route.PUT("/agencies/:id/updateAgencyLogo", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgencyLogo()
	}, authAction, GetRRContext))
	route.GET("/agencies/:id/fetch", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).FetchAgencyLogoLibrary()
	}, authAction, GetRRContext))
	route.DELETE("/agencies/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).DeleteAgency()
	}, authAction, GetRRContext))
	route.POST("/agencies/paymentreset", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).PaymentResetOfAgency()
	}, authAction, GetRRContext))
	route.POST("/agencies/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).DownloadAgencyReport()
	}, authAction, GetRRContext))
	route.POST("/agencies/byAgencyId/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).DownloadAgencyByAgencyIdReport()
	}, authAction, GetRRContext))
	route.POST("/agencyType/all", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAllAgencyType()
	}, authAction, GetRRContext))
	route.POST("/agencyBuyingGroup/all", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAllAgencyBuyingGroup()
	}, authAction, GetRRContext))

	route.POST("/marketingChannels/all", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAllMarketingChannels()
	}, authAction, GetRRContext))

	route.POST("/agencies/:id/signS3", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewImageUploadController(c, rrContext).SignS3WithAgency()
	}, authAction, GetRRContext))
	route.POST("/agencies/signS3", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewImageUploadController(c, rrContext).SignS3WithoutAgency()
	}, authAction, GetRRContext))
	route.POST("/agencies/emailIsAvailable", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).EmailIsAvailable()
	}, authAction, GetRRContext))
	route.POST("/agencies/deactiveAvailableAgent", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).DeactiveAvailableAgent()
	}, authAction, GetRRContext))
	route.POST("/agencies/registerAgencies", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).RegisterAgencies()
	}, authAction, GetRRContext))
	route.POST("/agencies/registerAgents", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).RegisterAgents()
	}, authAction, GetRRContext))
	route.POST("/agencies/getAgenciesFromFileImport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAgenciesFromFileImport()
	}, authAction, GetRRContext))
	route.POST("/agencies/:agencyId/getAgentsFromFileImport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).GetAgentsFromFileImport()
	}, authAction, GetRRContext))
	route.POST("/agencies/updateAgentToActivate", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAgencyController(c, rrContext).UpdateAgentToActivate()
	}, authAction, GetRRContext))
	//bookings
	route.POST("/bookings", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookings()
	}, authAction, GetRRContext))
	route.POST("/bookings/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBooking()
	}, authAction, GetRRContext))

	route.POST("/bookings/getSpecialRequests/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetSpecialRequests()
	}, authAction, GetRRContext))

	route.POST("/bookings/getComment", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingComment()
	}, authAction, GetRRContext))

	route.POST("/bookings/all", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingsAll()
	}, authAction, GetRRContext),
		middleware.GzipWithConfig(middleware.GzipConfig{
			Level: 9,
		}),
	)

	route.POST("/bookings/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).DownloadBookingReport()
	}, authAction, GetRRContext))
	route.POST("/bookings/roomresonly/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).DownloadRoomresOnlyReport()
	}, authAction, GetRRContext))

	route.POST("/bookings/heldbookings", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetHeldBookings()
	}, authAction, GetRRContext))
	route.GET("/bookings/heldbookings/download/:name/:fCheck", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).DownloadHeldbookingsReport()
	}, authAction, GetRRContext))

	route.POST("/bookings/filter/byprovider", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingsByProvider()
	}, authAction, GetRRContext))
	route.POST("/bookings/filter/providerAndRef", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingsByProviderAndRef()
	}, authAction, GetRRContext))
	route.POST("/bookings/matchesWithSupplierBooking", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetMatchesWithSupplierBooking()
	}, authAction, GetRRContext))

	route.POST("/bookings/DeferredConfirmed", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingsWithDeferredConfirmed()
	}, authAction, GetRRContext))
	route.POST("/bookings/DeferredHeld", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingsWithDeferredHeld()
	}, authAction, GetRRContext))
	route.GET("/bookings/DeferredConfirmed/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).DownloadDeferredConfirmedReport()
	}, authAction, GetRRContext))
	route.POST("/bookings/UpcomingPayment", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingsWithUpcomingPayment()
	}, authAction, GetRRContext))

	route.PUT("/bookings/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).UpdateBooking()
	}, authAction, GetRRContext))

	route.POST("/bookings/update_v2", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).UpdateBookingV2()
	}, authAction, GetRRContext))

	route.POST("/bookings/updateHcnSentAt", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).UpdateHcnSentAt()
	}, authAction, GetRRContext))

	route.POST("/bookings/updatePayDateAndType", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).UpdatePayDateAndType()
	}, authAction, GetRRContext))

	route.POST("/bookings/getPayLaterBookings", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetPayLaterBookings()
	}, authAction, GetRRContext))

	route.POST("/bookings/updateRoomDetails", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).UpdateBookingRoomDetails()
	}, authAction, GetRRContext))

	route.POST("/bookings/deleteRoom/:roomId", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).DeleteBookingRoom()
	}, authAction, GetRRContext))

	route.POST("/bookings/addNote", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).AddBookingNote()
	}, authAction, GetRRContext))

	route.PUT("/bookings/paiddate/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).UpdateBookingPaidDate()
	}, authAction, GetRRContext))
	route.POST("/bookings/nullpaiddate", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).GetBookingsNullPaidDate()
	}, authAction, GetRRContext))
	route.POST("/bookings/nullpaiddate/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).DownloadNullPaidDateReport()
	}, authAction, GetRRContext))
	route.POST("/bookings/updateAttractionCustomerInfo", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminBookingController(c, rrContext).UpdateAttractionCustomerInfo()
	}, authAction, GetRRContext))

	route.POST("/singlebookingconfirm", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewItineraryController(c, rrContext).ConfirmSingleBooking()
	}, authAction, GetRRContext))
	route.POST("/resendbookingconfirm", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingController(c, rrContext).ResendBookingConfirm()
	}, authAction, GetRRContext))
	route.POST("/resendbookingconfirm/preview", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingController(c, rrContext).PreviewConfirmEmail()
	}, authAction, GetRRContext))
	route.POST("/resendbookingconfirm/savepdf", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingController(c, GetRRContext(c, authAction)).SavePdfConfirmEmail()
	}, authAction, GetRRContext))
	route.POST("/singletransferconfirm", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewItineraryController(c, rrContext).ConfirmSingleTransfer()
	}, authAction, GetRRContext))
	route.POST("/booking/makeCoupon", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingController(c, GetRRContext(c, authAction)).MakeBookingCouponForAdmin()
	}, authAction, GetRRContext))
	route.POST("/bookings/sendEmailofHCN", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingController(c, rrContext).SendEmailofHCN()
	}, authAction, GetRRContext))

	//transfers
	route.POST("/transfers", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminTransferController(c, rrContext).GetTransfers()
	}, authAction, GetRRContext))
	route.POST("/transfers/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminTransferController(c, rrContext).GetTransfer()
	}, authAction, GetRRContext))
	route.POST("/transfers/supplierDiff/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminTransferController(c, rrContext).GetSupplierDiff()
	}, authAction, GetRRContext))
	/*route.PUT("/transfers/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminTransferController(c, rrContext).UpdateTransfer()
	}, authAction, GetRRContext))
	*/
	route.POST("/transfers/update_v2", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminTransferController(c, rrContext).UpdateTransferV2()
	}, authAction, GetRRContext))
	route.POST("/transfer/makeCoupon", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).MakeTransferCouponForAdmin()
	}, authAction, GetRRContext))
	route.POST("/resendtransferconfirm", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewTransferController(c, GetRRContext(c, authAction)).ResendTransferConfirm()
	}, authAction, GetRRContext))
	route.POST("/transfers/applySupplierDiff/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminTransferController(c, rrContext).ApplyTransferDiff()
	}, authAction, GetRRContext))

	//salesreports
	route.POST("/salesReports", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSalesReportController(c, rrContext).GetSalesReports()
	}, authAction, GetRRContext))
	route.POST("/hotelsalesReports", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSalesReportController(c, rrContext).GetHotelSalesReports()
	}, authAction, GetRRContext))
	route.POST("/salesReports/dashboard", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSalesReportController(c, rrContext).GetBookingsByConditions()
	}, authAction, GetRRContext))
	route.POST("/salesReports/dashboard/daily", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSalesReportController(c, rrContext).GetDailySalesReport()
	}, authAction, GetRRContext))
	route.POST("/salesReports/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSalesReportController(c, rrContext).DownloadSalesReport()
	}, authAction, GetRRContext))
	route.POST("/alertReports/dashboard", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAlertReportController(c, rrContext).GetAlertReport()
	}, authAction, GetRRContext))

	//monthreports
	route.POST("/getReportMonths", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewMonthReportController(c, rrContext).GetReportMonths()
	}, authAction, GetRRContext))
	route.POST("/searchMonthReport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewMonthReportController(c, rrContext).SearchMonthReport()
	}, authAction, GetRRContext))
	route.POST("/exportMonthReportCSV", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewMonthReportController(c, rrContext).ExportMonthReportCSV()
	}, authAction, GetRRContext))

	//future reports
	route.POST("/searchFutureReport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewFutureReportController(c, rrContext).SearchFutureReport()
	}, authAction, GetRRContext))
	route.POST("/exportFutureReportCSV", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewFutureReportController(c, rrContext).ExportFutureReportCSV()
	}, authAction, GetRRContext))

	//expedia checkin reports
	route.POST("/searchExpediaCheckInReport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewExpediaCheckInReportController(c, rrContext).SearchExpediaCheckInReport()
	}, authAction, GetRRContext))
	route.POST("/exportExpediaCheckInReportCSV", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewExpediaCheckInReportController(c, rrContext).ExportExpediaCheckInReportCSV()
	}, authAction, GetRRContext))

	//loyalty reports
	route.POST("/searchLoyaltyReport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewLoyaltyReportController(c, rrContext).SearchLoyaltyReport()
	}, authAction, GetRRContext))
	route.POST("/exportLoyaltyReportCSV", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewLoyaltyReportController(c, rrContext).ExportLoyaltyReportCSV()
	}, authAction, GetRRContext))

	//tier calculation reports
	route.POST("/searchTierReports", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewTierReportController(c, rrContext).SearchTierReport()
	}, authAction, GetRRContext))

	//duplicatereports
	route.POST("/duplicateReports", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewDuplicateReportController(c).GetDuplicateReports()
	}, authAction, GetRRContext))
	route.GET("/duplicateReports/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewDuplicateReportController(c).DownloadReport()
	}, authAction, GetRRContext))

	//affiliate
	route.POST("/affiliates", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAffiliateController(c).GetAffiliates()
	}, authAction, GetRRContext))

	//supplier
	route.POST("/suppliers", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierController(c).GetSuppliers()
	}, authAction, GetRRContext))

	//itineraries
	route.POST("/itineraries/holdAt", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).UpdateHoldDate()
	}, authAction, GetRRContext))
	//itineraries
	route.POST("/itineraries/cancelBooking", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).CancelBooking()
	}, authAction, GetRRContext))
	route.POST("/itineraries/getSupplierBookingInfo/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).GetSupplierBookingInfo()
	}, authAction, GetRRContext))
	route.POST("/itineraries/findSupplierBookingInfo/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).FindSupplierBookingInfo()
	}, authAction, GetRRContext))
	route.POST("/itinerary/voucher", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewItineraryController(c, GetRRContext(c, authAction)).ItineraryVoucherForAdmin()
	}, authAction, GetRRContext))
	route.POST("/itineraries/heldfaileditinerary", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).HeldFailedItinerary()
	}, authAction, GetRRContext))
	route.POST("/itineraries/fetchItineraryList", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).FetchItineraryList()
	}, authAction, GetRRContext))
	route.POST("/itineraries/getItinerary", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).GetItinerary()
	}, authAction, GetRRContext))
	route.POST("/itineraries/enableTemplateAccessType", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).EnableTemplateAccessType()
	}, authAction, GetRRContext))
	route.POST("/itineraries/disableTemplateAccessType", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).DisableTemplateAccessType()
	}, authAction, GetRRContext))
	route.POST("/itineraries/setTemplateAccess", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).SetTemplateAccess()
	}, authAction, GetRRContext))
	route.POST("/itineraries/startItineraryRange", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).StartItineraryRange()
	}, authAction, GetRRContext))
	route.POST("/itineraries/stopItineraryRange", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminItineraryController(c, rrContext).StopItineraryRange()
	}, authAction, GetRRContext))

	//commission
	route.POST("/commission/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewCommissionController(c, GetRRContext(c, authAction)).GetCommissions()
	}, authAction, GetRRContext))
	route.POST("/commission/get", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewCommissionController(c, GetRRContext(c, authAction)).GetCommission()
	}, authAction, GetRRContext))
	route.POST("/commission/add", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewCommissionController(c, GetRRContext(c, authAction)).CreateCommission()
	}, authAction, GetRRContext))
	route.PUT("/commission/update", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewCommissionController(c, GetRRContext(c, authAction)).UpdateCommission()
	}, authAction, GetRRContext))

	//contentblock
	route.POST("/contentblock/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).GetContentblocks()
	}, authAction, GetRRContext))
	route.POST("/contentblock/get", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).GetContentblock()
	}, authAction, GetRRContext))
	route.POST("/contentblock/add", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).CreateContentblock()
	}, authAction, GetRRContext))
	route.PUT("/contentblock/update", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).UpdateContentblock()
	}, authAction, GetRRContext))
	route.DELETE("/contentblock/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, rrContext).DeleteContentblock()
	}, authAction, GetRRContext))
	route.POST("/contentblock/isexist", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).ContentblockIsExist()
	}, authAction, GetRRContext))
	//contentblock item
	route.POST("/contentblockitem/add", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).CreateContentblockItem()
	}, authAction, GetRRContext))
	route.POST("/contentblockitem/get", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).GetContentblockItem()
	}, authAction, GetRRContext))
	route.DELETE("/contentblockitem/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, rrContext).DeleteContentblockItem()
	}, authAction, GetRRContext))
	route.PUT("/contentblockitem/update", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).UpdateContentblockItem()
	}, authAction, GetRRContext))
	//contentblock ads
	route.POST("/contentblockad/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).GetContentblockAds()
	}, authAction, GetRRContext))
	route.POST("/contentblockad/get", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).GetContentblockAd()
	}, authAction, GetRRContext))
	route.POST("/contentblockad/getReport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).GetContentblockAdReport()
	}, authAction, GetRRContext))
	route.POST("/contentblockad/add", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).CreateContentblockAd()
	}, authAction, GetRRContext))
	route.PUT("/contentblockad/update", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).UpdateContentblockAd()
	}, authAction, GetRRContext))
	route.DELETE("/contentblockad/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, rrContext).DeleteContentblockAd()
	}, authAction, GetRRContext))
	//contentblockitem type
	route.POST("/contentblockitemtype/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentblockController(c, GetRRContext(c, authAction)).GetContentblockItemTypes()
	}, authAction, GetRRContext))

	//verificationbooking
	route.POST("/verificationbooking/list", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewVerificationBookingController(c, GetRRContext(c, authAction)).GetVerificationBookings()
	}, authAction, GetRRContext))
	route.POST("/verificationbooking/get", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewVerificationBookingController(c, GetRRContext(c, authAction)).GetVerificationBooking()
	}, authAction, GetRRContext))
	route.POST("/verificationbooking/add", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewVerificationBookingController(c, GetRRContext(c, authAction)).CreateVerificationBooking()
	}, authAction, GetRRContext))
	route.PUT("/verificationbooking/update", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewVerificationBookingController(c, GetRRContext(c, authAction)).UpdateVerificationBooking()
	}, authAction, GetRRContext))

	//supplierstatement
	route.POST("/supplierstatement/list", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementController(c, GetRRContext(c, authAction)).GetSupplierStatements()
	}, authAction, GetRRContext))
	route.POST("/supplierstatement/get", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementController(c, GetRRContext(c, authAction)).GetSupplierStatement()
	}, authAction, GetRRContext))
	route.POST("/supplierstatement/add", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementController(c, GetRRContext(c, authAction)).CreateSupplierStatement()
	}, authAction, GetRRContext))
	route.PUT("/supplierstatement/update", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementController(c, GetRRContext(c, authAction)).UpdateSupplierStatement()
	}, authAction, GetRRContext))

	//supplierstatement booking
	route.POST("/supplierstatementbooking/list", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementBookingController(c, GetRRContext(c, authAction)).GetSupplierStatementBookings()
	}, authAction, GetRRContext))
	route.POST("/supplierstatementbooking/get", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementBookingController(c, GetRRContext(c, authAction)).GetSupplierStatementBooking()
	}, authAction, GetRRContext))
	route.POST("/supplierstatementbooking/add", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementBookingController(c, GetRRContext(c, authAction)).CreateSupplierStatementBooking()
	}, authAction, GetRRContext))
	route.PUT("/supplierstatementbooking/update", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementBookingController(c, GetRRContext(c, authAction)).UpdateSupplierStatementBooking()
	}, authAction, GetRRContext))
	route.POST("/supplierstatementbooking/delete", auth.AuthFinanceRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSupplierStatementBookingController(c, GetRRContext(c, authAction)).DeleteSupplierStatementBooking()
	}, authAction, GetRRContext))

	//supplierBooking
	route.POST("/supplierBooking/matchesWithBooking", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSupplierBookingController(c, rrContext).GetMatchesWithBooking()
	}, authAction, GetRRContext))
	route.POST("/supplierBooking/matchesWithBooking/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSupplierBookingController(c, rrContext).GetMatchWithBooking()
	}, authAction, GetRRContext))
	route.PUT("/supplierBooking/matchesWithBooking/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSupplierBookingController(c, rrContext).UpdateMatchWithBooking()
	}, authAction, GetRRContext))
	route.POST("/supplierBooking/matches/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminSupplierBookingController(c, rrContext).DownloadSupplierMatchReport()
	}, authAction, GetRRContext))

	//reports
	route.GET("/reports", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewReportController(c).GetReports()
	}, authAction, GetRRContext))
	route.GET("/reports/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewReportController(c).DownloadReport()
	}, authAction, GetRRContext))

	//stripe report
	route.POST("/stripereport/match", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminStripeReportController(c).GetMatches()
	}, authAction, GetRRContext))
	//stripe report
	route.POST("/stripereport/rronly", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminStripeReportController(c).GetRROnly()
	}, authAction, GetRRContext))
	//stripe report
	route.POST("/stripereport/stripeonly", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAdminStripeReportController(c).GetStripeOnly()
	}, authAction, GetRRContext))

	//hotels
	route.GET("/hotels", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotels()
	}, authAction, GetRRContext))
	route.GET("/hotels/:providerId/:hotelId", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotelAll()
	}, authAction, GetRRContext))
	route.GET("/hotels/:providerId/:hotelId/general", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotelGeneral()
	}, authAction, GetRRContext))
	route.GET("/hotels/:providerId/:hotelId/descriptions", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotelDescriptions()
	}, authAction, GetRRContext))
	route.GET("/hotels/:providerId/:hotelId/images", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotelImages()
	}, authAction, GetRRContext))
	route.GET("/hotels/:providerId/:hotelId/rooms", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotelRooms()
	}, authAction, GetRRContext))
	route.GET("/hotels/:providerId/:hotelId/facilities", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotelFacilities()
	}, authAction, GetRRContext))
	route.GET("/hotels/:providerId/:hotelId/destinations", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetHotelDestinations()
	}, authAction, GetRRContext))
	route.GET("/hotels/prices/:hotelId", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewHotelController(c).GetProviderPrices()
	}, authAction, GetRRContext))

	//providers
	route.GET("/providers", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderController(c, rrContext).GetProviders()
	}, authAction, GetRRContext))
	route.GET("/providers/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderController(c, rrContext).GetProvider()
	}, authAction, GetRRContext))
	route.POST("/providers", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderController(c, rrContext).CreateProvider()
	}, authAction, GetRRContext))
	route.PUT("/providers/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderController(c, rrContext).UpdateProvider()
	}, authAction, GetRRContext))
	route.DELETE("/providers/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderController(c, rrContext).DeleteProvider()
	}, authAction, GetRRContext))

	route.POST("/providers/updatestatus", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderController(c, rrContext).UpdateStatusProvider()
	}, authAction, GetRRContext))

	//providerlogs
	route.POST("/providerlog/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderlogController(c, GetRRContext(c, authAction)).GetProviderlogs()
	}, authAction, GetRRContext))

	route.POST("/provideractionlog", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewProviderlogController(c, GetRRContext(c, authAction)).GetProviderActionLog()
	}, authAction, GetRRContext))

	// poa invoices
	route.GET("/poainvoicelist", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewPayableInvoiceGroupController(c, rrContext).List()
	}, authAction, GetRRContext))

	route.GET("/poainvoicepagelist", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewPayableInvoiceGroupController(c, rrContext).PaginatedList()
	}, authAction, GetRRContext))

	route.POST("/poainvoicefilter", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewPayableInvoiceGroupController(c, rrContext).Filter()
	}, authAction, GetRRContext))

	route.POST("/confirmpayment", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewPayableInvoiceGroupController(c, rrContext).ConfirmPayment()
	}, authAction, GetRRContext))

	route.GET("/poagroupinvoiceslist", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewPayableInvoiceGroupController(c, rrContext).GetByGroupId()
	}, authAction, GetRRContext))

	route.GET("/poadate/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewPayableInvoiceGroupController(c, rrContext).GetPoaDateList()
	}, authAction, GetRRContext))

	route.POST("/payable-invoice-poa-report", func(c echo.Context) error {
		return NewPayableInvoiceGroupController(c, GetRRContext(c, authAction)).ReportByPoa()
	})

	route.POST("/payable-invoice-group-report", func(c echo.Context) error {
		return NewPayableInvoiceGroupController(c, GetRRContext(c, authAction)).ReportByGroupId()
	})

	route.POST("/payable-invoice-group-report-excel", func(c echo.Context) error {
		return NewPayableInvoiceGroupController(c, GetRRContext(c, authAction)).ExcelReportByGroupId()
	})

	route.POST("/payable-invoice-group-report-pdf", func(c echo.Context) error {
		return NewPayableInvoiceGroupController(c, GetRRContext(c, authAction)).PdfReportByGroupId()
	})

	//activepropertylist
	route.GET("/activepropertylists", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewActivepropertylistController(c, rrContext).GetActivepropertylists()
	}, authAction, GetRRContext))
	route.GET("/activepropertylists/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewActivepropertylistController(c, rrContext).GetActivepropertylist()
	}, authAction, GetRRContext))
	route.POST("/activepropertylists", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewActivepropertylistController(c, rrContext).CreateActivepropertylist()
	}, authAction, GetRRContext))
	route.PUT("/activepropertylists/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewActivepropertylistController(c, rrContext).UpdateActivepropertylist()
	}, authAction, GetRRContext))
	route.DELETE("/activepropertylists/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewActivepropertylistController(c, rrContext).DeleteActivepropertylist()
	}, authAction, GetRRContext))

	//clarifipropertymappings
	route.GET("/clarifipropertymappings/:clarifiId", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewClarifiPropertyMappingController(c).GetClarifiPropertyMappings()
	}, authAction, GetRRContext))
	route.GET("/clarifipropertymappings/:providerId/:supplierId", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewClarifiPropertyMappingController(c).GetClarifiPropertyMapping()
	}, authAction, GetRRContext))
	route.POST("/clarifipropertymappings", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewClarifiPropertyMappingController(c).CreateClarifiPropertyMapping()
	}, authAction, GetRRContext))
	route.DELETE("/clarifipropertymappings/:clarifiId/:providerId", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewClarifiPropertyMappingController(c).DeleteClarifiPropertyMapping()
	}, authAction, GetRRContext))
	route.DELETE("/clarifipropertymappings/:clarifiId/:providerId/:supplierId", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewClarifiPropertyMappingController(c).DeleteClarifiPropertyMappingBySupplier()
	}, authAction, GetRRContext))

	route.POST("/test/test1", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewAbcController(c, GetRRContext(c, authAction)).Test1()
	}, authAction, GetRRContext))

	//contentitem
	route.POST("/contentitems/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentitemController(c, rrContext).GetContentitems()
	}, authAction, GetRRContext))
	route.GET("/contentitems/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentitemController(c, rrContext).GetContentitem()
	}, authAction, GetRRContext))
	route.POST("/contentitems", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentitemController(c, rrContext).CreateContentitem()
	}, authAction, GetRRContext))
	route.PUT("/contentitems/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentitemController(c, rrContext).UpdateContentitem()
	}, authAction, GetRRContext))
	route.DELETE("/contentitems/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentitemController(c, rrContext).DeleteContentitem()
	}, authAction, GetRRContext))
	route.POST("/contentitems/jsonexport", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewContentitemController(c, rrContext).ContentitemJsonExport()
	}, authAction, GetRRContext))

	//bookingerror
	route.POST("/bookingerror/list", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingerrorController(c, rrContext).GetBookingerrors()
	}, authAction, GetRRContext))
	route.POST("/bookingerror/get", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingerrorController(c, rrContext).GetBookingerror()
	}, authAction, GetRRContext))
	route.POST("/bookingerror", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingerrorController(c, rrContext).CreateBookingerror()
	}, authAction, GetRRContext))
	route.DELETE("/bookingerror/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingerrorController(c, rrContext).DeleteBookingerror()
	}, authAction, GetRRContext))

	//dashboard report apis
	route.POST("/dashboardreport/listAll", auth.AuthRequired(func(c echo.Context) error {
		return NewDashboardreportController(c, GetRRContext(c, authAction)).ListAll()
	}))
	route.POST("/dashboardreport/getByType", auth.AuthRequired(func(c echo.Context) error {
		return NewDashboardreportController(c, GetRRContext(c, authAction)).GetByType()
	}))
	route.POST("/dashboardreport/getDashboardBookingStatusesReport", auth.AuthRequired(func(c echo.Context) error {
		return NewDashboardreportController(c, GetRRContext(c, authAction)).GetDashboardBookingStatusesReport()
	}))

	//users_timecount report apis
	route.POST("/userstimecount/listAll", auth.AuthRequired(func(c echo.Context) error {
		return NewUsersTimecountController(c, GetRRContext(c, authAction)).ListAll()
	}))
	// route.POST("/userstimecount/getByType", auth.AuthRequired(func(c echo.Context) error {
	// 	return NewDashboardreportController(c, GetRRContext(c, authAction)).GetByType()
	// }))

	// suppierperformance report apis
	route.POST("/supplierperformance/listAll", auth.AuthRequired(func(c echo.Context) error {
		return NewSupplierPerformanceController(c, GetRRContext(c, authAction)).ListAll()
	}))
	route.POST("/supplierperformance/download/:name", auth.AuthRequired(func(c echo.Context) error {
		return NewSupplierPerformanceController(c, GetRRContext(c, authAction)).DownloadSupplierPerformanceReport()
	}))
	route.POST("/booking/getRefunds", auth.AuthRequired(func(c echo.Context) error {
		return NewRefundController(c, GetRRContext(c, authAction)).GetList()
	}))
	route.POST("/booking/getRefundById/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewRefundController(c, GetRRContext(c, authAction)).GetRefundById()
	}))
	route.POST("/booking/getRefundsByBookingId/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewRefundController(c, GetRRContext(c, authAction)).GetRefundsByBookingId()
	}))
	route.POST("/booking/refunds", auth.AuthRequired(func(c echo.Context) error {
		return NewRefundController(c, GetRRContext(c, authAction)).CreateOrUpdate()
	}))
	route.POST("/booking/refunds/tomanual/:id", auth.AuthRequired(func(c echo.Context) error {
		return NewRefundController(c, GetRRContext(c, authAction)).ToManualRefund()
	}))
	route.POST("/booking/executeRefund/:id/:amount", auth.AuthRequired(func(c echo.Context) error {
		return NewRefundController(c, GetRRContext(c, authAction)).RefundExecute()
	}))
	route.POST("/bookings/hotelbooking/cancel/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingController(c, rrContext).HotelBookingCancel()
	}, authAction, GetRRContext))
	route.POST("/bookings/clickToCapture", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewBookingController(c, rrContext).ClickToCapture()
	}, authAction, GetRRContext))

	//exchange rate
	route.GET("/exchangerates", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewExchangeRateController(c, rrContext).GetExchangeRates()
	}, authAction, GetRRContext))
	route.GET("/exchangerates/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewExchangeRateController(c, rrContext).GetExchangeRate()
	}, authAction, GetRRContext))
	route.POST("/exchangerates", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewExchangeRateController(c, rrContext).CreateExchangeRate()
	}, authAction, GetRRContext))
	route.PUT("/exchangerates/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewExchangeRateController(c, rrContext).UpdateExchangeRate()
	}, authAction, GetRRContext))
	route.DELETE("/exchangerates/:id", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewExchangeRateController(c, rrContext).DeleteExchangeRate()
	}, authAction, GetRRContext))

	// countrystate list api
	route.GET("/countrystate/:country_code", auth.AuthRequired(func(c echo.Context) error {
		return NewCountryStateController(c, GetRRContext(c, authAction)).ListStatesByCountryCode()
	}))

	// acquisitionsource list api
	route.GET("/acquisitionsource/listAll", auth.AuthRequired(func(c echo.Context) error {
		return NewAcquisitionSourceController(c, GetRRContext(c, authAction)).List()
	}))
	route.POST("/segmentationreport/getMatrix", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSegmentationController(c, rrContext).GetMatrix()
	}, authAction, GetRRContext))
	route.POST("/segmentationreport/getAgentsList", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSegmentationController(c, rrContext).GetAgentsList()
	}, authAction, GetRRContext))
	route.POST("/segmentationreport/download/:name", auth.AuthAdminRequired(func(c echo.Context, rrContext *rrcontext.Context) error {
		return NewSegmentationController(c, rrContext).DownloadAgentsLists()
	}, authAction, GetRRContext))

	route = app.Group("/v2/api")

	//External API Routes
	route.POST("/login", func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).APILogin(authKey)
	})

	route.Use(middleware.JWT([]byte(authKey)))

	route.POST("/pullBookingsIdsByCheckIn", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).PullBookingsIdsByCheckInPost()
	}))

	route.GET("/pullBookingsIdsByCheckIn", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).PullBookingsIdsByCheckInGet()
	}))
	route.POST("/pullBookingsIdsByModified", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).PullBookingsIdsByModifiedPost()
	}))

	route.GET("/pullBookingsIdsByModified", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).PullBookingsIdsByModifiedGet()
	}))

	route.POST("/pullBookingDetails", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).PullBookingDetailsByIdPost()
	}))
	route.GET("/pullBookingDetails", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).PullBookingDetailsByIdGet()
	}))
	route.POST("/pullsearchForAvailabilityHotel", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).SearchForAvailabilityHotel()
	}))
	route.POST("/pullpreBook", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).PreBooking()
	}))
	/*route.POST("/api/rebook", auth.APIAuthRequired(func(c echo.Context) error {
		return NewExternalAPIController(c, GetRRContext(c, authAction)).MakeReBooking()
	}))*/
	//External API Routes End
}
