package model

type CreditLimitInfo struct {
	CreditLimit             float32 `json:"credit_limit"`
	CreditDeferLimit        float32 `json:"credit_defer_limit"`
	UnpaidTotal             float32 `json:"unpaid_total"`
	NotBilledTotal          float32 `json:"not_billed_total"`
	RemainingCredit         float32 `json:"remaining_credit"`
	RemainingDeferredCredit float32 `json:"remaining_defer_credit"`
}
