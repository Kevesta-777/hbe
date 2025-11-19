package action

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model"
	"strconv"

	uuid "github.com/satori/go.uuid"
)

func (m *BookingAction) BookingSpecialRequest(request *model.SaveSpecialRequest) *model.SpecialRequestResponse {

	Status := ""
	ErrorMessage := ""
	booking := m.BookingRepository.Get(request.BookingId)

	if booking.ProviderId == 6 {
		guid := uuid.Must(uuid.NewV4())
		sessionId := fmt.Sprintf("%s", guid)
		ipAddress := m.Context.Request.Header.Get("X-Forwarded-For")
		userAgent := m.Context.Request.Header.Get("User-Agent")
		bookingSpecialRequestRequest := &models.BookingSpecialRequestRequest{
			BaseRequest: models.BaseRequest{
				SessionId:  sessionId,
				IpAddress:  ipAddress,
				UserAgent:  userAgent,
				AgencyId:   request.AgencyId,
				UserId:     booking.UserId,
				ProviderId: booking.ProviderId,
			},
			InternalRef:    strconv.Itoa(booking.BookingId),
			Ref:            booking.ProviderBookingRef,
			SpecialRequest: request.SpecialRequest,
		}

		bookingSpecialRequestResponse := m.HbeClient.SendSpecialRequest(bookingSpecialRequestRequest)
		fmt.Println("sendSpecialRequest", bookingSpecialRequestRequest, bookingSpecialRequestResponse)
		if bookingSpecialRequestResponse == nil {
			Status = "500"
			ErrorMessage = "Special Request has been failed with status code: 500"
		} else {
			if bookingSpecialRequestResponse.Status == "200" {
				if len(bookingSpecialRequestResponse.ErrorMessages) == 0 {
					Status = bookingSpecialRequestResponse.Status
					ErrorMessage = ""
				} else {
					errMessages := ""
					for _, errMessage := range bookingSpecialRequestResponse.ErrorMessages {
						errMessages = errMessages + errMessage.Message
						errMessages = errMessages + "<br/>"
					}
					Status = bookingSpecialRequestResponse.Status
					ErrorMessage = "Special Request has been submitted with errors: " + errMessages
				}
			} else {
				if len(bookingSpecialRequestResponse.ErrorMessages) == 0 {
					Status = bookingSpecialRequestResponse.Status
					ErrorMessage = "Special Request has been failed with status code: " + bookingSpecialRequestResponse.Status
				} else {
					errMessages := ""
					for _, errMessage := range bookingSpecialRequestResponse.ErrorMessages {
						errMessages = errMessages + errMessage.Message
						errMessages = errMessages + "<br/>"
					}

					Status = bookingSpecialRequestResponse.Status
					ErrorMessage = "Special Request has been failed with errors: " + errMessages
				}
			}
		}
		err := m.BookingRepository.SaveSpecialRequest(request.BookingId, request.SpecialRequest)
		if err != nil {
			ErrorMessage += " Database update fail."
		}
	} else {
		err := m.BookingRepository.SaveSpecialRequest(request.BookingId, request.SpecialRequest)

		if err == nil {
			Status = "200"
			ErrorMessage = ""
		} else {
			Status = "500"
			ErrorMessage = "Special Request has been failed with status code: 500"
		}
	}

	m.EmailAction.SendSpecialrequest(request.BookingId, request.SpecialRequest)

	return &model.SpecialRequestResponse{
		Status:       Status,
		ErrorMessage: ErrorMessage,
	}
}

func (m *BookingAction) BookingSpecialRequestWithOption(request *model.SaveSpecialRequestWithOption) *model.SpecialRequestResponse {

	Status := ""
	ErrorMessage := ""
	booking := m.BookingRepository.Get(request.BookingId)

	if request.Type == 1 {
		if booking.ProviderId == 6 {
			guid := uuid.Must(uuid.NewV4())
			sessionId := fmt.Sprintf("%s", guid)
			ipAddress := m.Context.Request.Header.Get("X-Forwarded-For")
			userAgent := m.Context.Request.Header.Get("User-Agent")
			bookingSpecialRequestRequest := &models.BookingSpecialRequestRequest{
				BaseRequest: models.BaseRequest{
					SessionId:  sessionId,
					IpAddress:  ipAddress,
					UserAgent:  userAgent,
					AgencyId:   request.AgencyId,
					UserId:     booking.UserId,
					ProviderId: booking.ProviderId,
				},
				InternalRef:    strconv.Itoa(booking.BookingId),
				Ref:            booking.ProviderBookingRef,
				SpecialRequest: request.SpecialRequest,
			}

			bookingSpecialRequestResponse := m.HbeClient.SendSpecialRequest(bookingSpecialRequestRequest)
			fmt.Println("sendSpecialRequest", bookingSpecialRequestRequest, bookingSpecialRequestResponse)
			if bookingSpecialRequestResponse == nil {
				Status = "500"
				ErrorMessage = "Special Request has been failed with status code: 500"
			} else {
				if bookingSpecialRequestResponse.Status == "200" {
					if len(bookingSpecialRequestResponse.ErrorMessages) == 0 {
						Status = bookingSpecialRequestResponse.Status
						ErrorMessage = ""
					} else {
						errMessages := ""
						for _, errMessage := range bookingSpecialRequestResponse.ErrorMessages {
							errMessages = errMessages + errMessage.Message
							errMessages = errMessages + "<br/>"
						}
						Status = bookingSpecialRequestResponse.Status
						ErrorMessage = "Special Request has been submitted with errors: " + errMessages
					}
				} else {
					if len(bookingSpecialRequestResponse.ErrorMessages) == 0 {
						Status = bookingSpecialRequestResponse.Status
						ErrorMessage = "Special Request has been failed with status code: " + bookingSpecialRequestResponse.Status
					} else {
						errMessages := ""
						for _, errMessage := range bookingSpecialRequestResponse.ErrorMessages {
							errMessages = errMessages + errMessage.Message
							errMessages = errMessages + "<br/>"
						}

						Status = bookingSpecialRequestResponse.Status
						ErrorMessage = "Special Request has been failed with errors: " + errMessages
					}
				}
			}
			m.BookingRepository.SaveSpecialRequest(request.BookingId, request.SpecialRequest)
			createdId := m.BookingAgentRequestRepository.SaveBookingAgentRequest(request.BookingId, booking.UserId, request.Type, request.SpecialRequest)
			if createdId < 0 {
				ErrorMessage += " Database update fail."
			}
		} else {
			err := m.BookingRepository.SaveSpecialRequest(request.BookingId, request.SpecialRequest)

			if err == nil {
				Status = "200"
				ErrorMessage = ""
			} else {
				Status = "500"
				ErrorMessage = "Special Request has been failed with status code: 500"
			}
		}
	}
	specialRequestId := m.BookingAgentRequestRepository.SaveBookingAgentRequest(request.BookingId, booking.UserId, request.Type, request.SpecialRequest)
	m.EmailAction.SendSpecialrequestWithOption(specialRequestId, request.BookingId, request.SpecialRequest, request.Type)
	m.EmailAction.SendSpecialrequestWithOptionToAgent(specialRequestId, request.BookingId, request.SpecialRequest, request.Type)
	return &model.SpecialRequestResponse{
		Status:       Status,
		ErrorMessage: ErrorMessage,
	}
}
