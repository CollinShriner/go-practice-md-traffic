package handling

import (
	"fmt"
)

// Custom struct that inherits the error interface to allow us to specify the response code that should be returned
type HttpResponseError struct {
	StatusCode int
	Message    string
}

// Error function that needs to exist to be inherit the error interface
func (httpResponseError *HttpResponseError) Error() string {
	return fmt.Sprintf("%d Status: %s", httpResponseError.StatusCode, httpResponseError.Message)
}

// Common response code so add way to easily create HttpResponseError with that status
// Would create more of these if more bad response statuses could be returned from this app
func BadRequestError(message string) *HttpResponseError {
	return &HttpResponseError{400, message}
}
