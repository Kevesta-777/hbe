package controller

import "encoding/json"

type JsonResponse struct {
	Body interface{} `json:"body"`

	Error *JsonResponseError `json:"error,omitempty"`
}

func (m *JsonResponse) Marshal() string {

	data, err := json.Marshal(m)

	if err != nil {
		panic(err)
	}

	return string(data)
}

type JsonResponseError struct {
	Message string `json:"message"`
}

func GenerateJsonError(err error) *JsonResponseError {
	if err != nil {
		return &JsonResponseError{Message: err.Error()}
	}

	return nil
}
