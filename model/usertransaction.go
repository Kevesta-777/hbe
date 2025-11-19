package model

import (
	"roomres/repository"
	"time"
)

type UserTransactionRequest struct {
	AgencyId int
	UserId   int

	TotalAmount float32
	PointsToUse float32

	Items []*UserTransactionItem
}

type UserTransactionItem struct {
	ObjectType repository.UserTransactionObjectType
	ObjectId   int

	Amount float32
}

type UserTransactionResponse struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	TotalAmount  float32 `json:"totalAmount"`
	ChargeAmount float32 `json:"chargeAmount"`
	PointsAmount float32 `json:"pointsAmount"`
	PointsEarned float32 `json:"pointsEarned"`

	FullAmountPaidByPoints bool `json:"fullAmountPaidByPoints"`

	Success bool   `json:"success"`
	Message string `json:"message"`

	TransactionIds  []int     `json:"transactionIds"`
	TransactionDate time.Time `json:"transactionDate"`

	Items []*UserTransactionResponseItem `json:"items"`
}

func (m *UserTransactionResponse) GetIndexedItems() map[int]*UserTransactionResponseItem {

	indexedItems := map[int]*UserTransactionResponseItem{}

	for _, v := range m.Items {

		indexedItems[v.BookingId] = v
	}

	return indexedItems
}

type UserTransactionResponseItem struct {
	BookingId int `json:"bookingId"`

	TotalAmount  float32 `json:"totalAmount"`
	ChargeAmount float32 `json:"chargeAmount"`
	PointsAmount float32 `json:"pointsAmount"`
}

type UserTransactionBookingRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	TotalAmount float32 `json:"totalAmount"`
	PointsToUse float32 `json:"pointsToUse"`

	BookingId int `json:"bookingId"`
}

type UserTransactionRefundRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ObjectType repository.UserTransactionObjectType `json:"objectType"`
	ObjectId   int                                  `json:"objectId"`

	Amount float32 `json:"amount"`
}

type UserTransactionRefundResponse struct {
	Request *UserTransactionRefundRequest `json:"request"`

	RefundAmount      float32 `json:"refundAmount"`
	RefundPointAmount float32 `json:"refundPointAmount"`

	TransactionIds []int `json:"transactionIds"`

	Success bool `json:"success"`
}

type UserTransactionObject struct {
	AgencyId int

	ObjectType repository.UserTransactionObjectType
	ObjectId   int
}

type ObjectTransactionStatus struct {
	UserObject *UserTransactionObject

	ObjectTransactions []*repository.UserTransaction

	AmountBalance      float32
	PointAmountBalance float32

	EarningBalances map[int]float32
}
