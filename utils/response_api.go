package utils

type ResponseApi struct {
	Error *ResponseApiError `json:"error,omitempty"`
}

type ResponseApiError struct {
	Message string `json:"message"`
}
