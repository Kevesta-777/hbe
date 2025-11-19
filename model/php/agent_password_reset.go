package php

type AgentPasswordResetEmailRequest struct {
	Email      string `json:"email"`
	IsFrontEnd int    `json:"isFrontEnd"`
}

type AgentPasswordResetResponse struct {
	ResultCode int `json:"resultCode"`
}

const (
	AgentPasswordResetCode_FAILED  = 0
	AgentPasswordResetCode_SUCCESS = 1
	AgentPasswordResetCode_NOEMAIL = 2
)
