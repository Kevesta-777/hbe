package model

type GenericResponse struct {
	Success      bool   `json:"sucess"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}
