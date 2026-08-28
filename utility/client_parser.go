package utility

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// This is a custom parser I made to reduce code repitition
// In this app, it is basically useless since we make only one client request,
// but would be useful if a lot of requests needed to be made with different response structs
func ParsedDo[T any](client *http.Client, request *http.Request) (T, error) {
	var result T

	response, err := client.Do(request)

	if err != nil {
		return result, err
	}

	if err := readResponse(response, &result); err != nil {
		return result, err
	}

	return result, nil
}

func readResponse[T any](resp *http.Response, generic *T) error {
	defer resp.Body.Close()

	// If this were to be expanded upon, I would allow a slice of acceptable response codes to be passed as a parameter
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Response returned an invalid status code of %v", resp.Status)
	}

	err := json.NewDecoder(resp.Body).Decode(generic)

	if err != nil {
		return errors.New("Failed to parse body")
	}

	return nil
}
