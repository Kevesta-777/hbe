// package repository

// import (
// 	"time"
// )

// func (m *BookingAgentRequestRepository) GetSpecialRequests(bookingId int) []*BookingAgentRequest {

// 	ormDb := m.GetConnection()
// 	var specialRequests []*BookingAgentRequest

// 	err := ormDb.Exec(`select * bookingagentrequest where booking_id = ?`,bookingId)
// 	ormDb.Where("booking_id = ?", bookingId).Find(&specialRequests)

// 	return specialRequests
// }

package repository

import (
	"time"
)

type BookingAgentRequest struct {
	Id             int       `gorm:"primary_key;column:id"`
	BookingId      int       `gorm:"column:booking_id"`
	UserId         int       `gorm:"column:user_id"`
	RequestTypeId  int       `gorm:"column:request_type_id"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"-"`
	RequestMessage string    `gorm:"column:request_message"`
}

func (m *BookingAgentRequest) TableName() string {
	return "bookingagentrequest"
}

type IBookingAgentRequestRepository interface {
	GetSpecialRequests(bookingId int) []*BookingAgentRequest
	SaveBookingAgentRequest(bookingId int, userId int, requestTypeId int, requestMessage string) int
}

type BookingAgentRequestRepository struct {
	BaseRepository
}

func NewBookingAgentRequestRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BookingAgentRequestRepository {

	rep := &BookingAgentRequestRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BookingAgentRequestRepository) SaveBookingAgentRequest(bookingId int, userId int, requestTypeId int, requestMessage string) int {
	ormDb := m.GetConnection()
	cb := &BookingAgentRequest{
		BookingId:      bookingId,
		UserId:         userId,
		RequestTypeId:  requestTypeId,
		RequestMessage: requestMessage,
		CreatedAt:      time.Now(),
	}
	ormDb.Model(&BookingAgentRequest{}).Create(&cb)
	return cb.Id

}

func (m *BookingAgentRequestRepository) GetSpecialRequests(bookingId int) []*BookingAgentRequest {

	ormDb := m.GetConnection()
	var specialRequests []*BookingAgentRequest

	ormDb.Where("booking_id = ?", bookingId).Order("created_at").Find(&specialRequests)

	return specialRequests
}
