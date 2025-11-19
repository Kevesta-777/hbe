package loyalty

import (
	"time"
)

const (
	TransactionSuccess               = 0
	TransactionFailedNotEnoughCredit = 1
)

type TransactionStatus int

type TransactionRequest struct {
	MemberId     int
	Amount       float32
	CommitedDate time.Time
}

type TransactionResponse struct {
	TransactionId int
	Status        TransactionStatus
}

type CancellationRequest struct {
	MemberId      int
	TransactionId int
}

type BalanceRequest struct {
	MemberId int
}

type BalanceResponse struct {
	AvailableAmount float32
	PendingAmount   float32
}

type ILoyaltyManager interface {
	SubmitTransaction(request *TransactionRequest) *TransactionResponse
	CheckTransaction(request *TransactionRequest) *TransactionResponse
	CancelTransaction(request *CancellationRequest)

	CheckBalance(request *BalanceRequest) *BalanceResponse
}

type LoyaltyManager struct {

	// keep loyalty repository here
}

func NewLoyaltyManager() {
	return &LoyaltyManager{}
}

func (m *LoyaltyManager) SubmitTransaction(request *TransactionRequest) *TransactionResponse {

	return &TransactionResponse{TransactionId: 111, Status: TransactionSuccess}
}

func (m *LoyaltyManager) CheckTransaction(request *TransactionRequest) *TransactionResponse {

	return &TransactionResponse{TransactionId: 0, Status: TransactionSuccess}
}

func (m *LoyaltyManager) CancelTransaction(rquest *CancellationRequest) {
}

func (m *LoyaltyManager) CheckBalance(request *BalanceRequest) *BalanceResponse {

	return &BalanceResponse{AvailableAmount: 100.0, PendingAmount: 20.0}
}
