package action

import (
	"fmt"
	"roomres/action/email"
	"roomres/hbemodels/models"
	"roomres/hbemodels/providers/rapid"
	"roomres/model/bookingnotification"
	"roomres/repository"
	"roomres/rrcontext"
	"strconv"
)

type HbeNotificationAction struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction

	BookingNotificationRepository repository.IBookingNotificationRepository
	ProfileRepository             repository.IProfileRepository
}

func NewHbeNotificationAction(context *rrcontext.Context) *HbeNotificationAction {
	return &HbeNotificationAction{
		Context: context,

		EmailAction: email.NewEmailAction(context),

		BookingNotificationRepository: context.RepositoryFactory.CreateBookingNotificationRepository(),
		ProfileRepository:             context.RepositoryFactory.CreateProfileRepository(),
	}
}

func (m *HbeNotificationAction) CheckAuthorizationToken(token string, request *models.Event) bool {

	if ok, apiKey, signature, timestamp := rapid.DisassembleAuthorizationToken(token); ok {

		profile := m.ProfileRepository.Get(repository.ProfileIdAuEnum, true)

		var rapidSettings = rapid.NewRapidSettings(profile.GetVariableValueOrEmpty(repository.HotelCollectSettingsEnum))

		if rapidSettings != nil {

			signatureA := rapid.GenerateAuthorizationSignature(rapidSettings.ApiKey, rapidSettings.SharedSecret, timestamp)

			fmt.Println(rapidSettings.ApiKey, signatureA, timestamp)

			if rapidSettings.ApiKey == apiKey && signature == signatureA {

				return true
			}
		}
	}

	return false
}

func (m *HbeNotificationAction) Receive(request *models.Event) {

	bookingNotificationDb := &bookingnotification.BookingNotificationDb{
		BookingNotification: &repository.BookingNotification{EventId: request.EventId},
	}

	if value, err := strconv.Atoi(request.AffiliateReferenceId); err == nil {

		bookingNotificationDb.BookingNotification.BookingId.Int64 = int64(value)
		bookingNotificationDb.BookingNotification.BookingId.Valid = true
	}

	if request.ItineraryId != "" {

		bookingNotificationDb.BookingNotification.BookingRef.String = request.ItineraryId
		bookingNotificationDb.BookingNotification.BookingRef.Valid = true
	}

	bookingNotificationDb.Details = &bookingnotification.BookingNotificationDetails{Event: request}

	bookingNotificationDb.UpdateBookingNotificationData()

	m.BookingNotificationRepository.Save(bookingNotificationDb.BookingNotification)

	if bookingNotificationDb.BookingNotification.BookingId.Valid {
		m.EmailAction.SendAdminBookingNotification(int(bookingNotificationDb.BookingNotification.BookingId.Int64), 0, request)
	}
}
