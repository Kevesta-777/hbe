package model

import (
	"encoding/json"
	"fmt"
	"roomres/repository"
	"roomres/utils"
)

type RefundLogDb struct {

	RefundLog *repository.RefundLog

	RequestLog *utils.EnettDebitRequest
}

func (m *RefundLogDb) UpdateRequestLogData() {

	m.RefundLog.RequestLogJson = "{}"

	if m.RequestLog == nil {
		return
	}

	data, err := json.Marshal(m.RequestLog)

	if err != nil {
		fmt.Println(err)
		return
	}

	m.RefundLog.RequestLogJson = string(data)
}
