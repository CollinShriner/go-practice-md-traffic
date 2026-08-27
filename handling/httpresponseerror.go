package handling

import (
	"fmt"
)

type HttpResponseError struct {
	StatusCode int
	Message    string
}

func (httpResponseError *HttpResponseError) Error() string {
	return fmt.Sprintf("%d Status: %s", httpResponseError.StatusCode, httpResponseError.Message)
}

func BadRequestError(message string) *HttpResponseError {
	return &HttpResponseError{400, message}
}
