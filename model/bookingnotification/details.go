package bookingnotification

import "roomres/hbemodels/models"

type BookingNotificationDetails struct {
	Event *models.Event `json:"event"`
}
