package errors

type HttpCode int

const (
	HttpOk               HttpCode = 200
	HttpUnauthorised              = 401
	HttpApplicationError          = 500
)

type HttpError struct {
	Code    HttpCode
	Message string
}

func New(code HttpCode, message string) *HttpError {
	return &HttpError{Code: code, Message: message}
}

func (m *HttpError) String() string {
	return m.Message
}
