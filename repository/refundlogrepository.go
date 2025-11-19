package repository

import (
	"fmt"
)

type RefundLog struct {
	Id             int     `gorm:"primary_key;column:id"`
	BookingId      int     `gorm:"column:booking_id"`
	RefundId       int     `gorm:"column:refund_id"`
	Amount         float32 `gorm:"column:amount"`
	RequestLogJson string  `gorm:"column:request_log"`
}

func (m *RefundLog) TableName() string {
	return "refundlog"
}

type IRefundLogRepository interface {
	Save(item *RefundLog) *RefundLog
}

type RefundLogRepository struct {
	BaseRepository
}

func NewRefundLogRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *RefundLogRepository {

	rep := &RefundLogRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *RefundLogRepository) Save(item *RefundLog) *RefundLog {

	ormDb := m.GetConnection()

	if item.Id == 0 {
		errDb := ormDb.Create(item)
		if errDb.Error != nil {
			fmt.Println("(m *RefundLogRepository) Create(item *RefundLog)", ormDb.Error)
		}
	} else {
		errDb := ormDb.Save(item)
		if errDb.Error != nil {
			fmt.Println("(m *RefundLogRepository) Save(item *RefundLog)", ormDb.Error)
		}
	}

	return item
}
