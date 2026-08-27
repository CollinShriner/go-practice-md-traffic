package utility

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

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

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Response returned an invalid status code of %v", resp.Status)
	}

	err := json.NewDecoder(resp.Body).Decode(generic)

	if err != nil {
		return errors.New("Failed to parse body")
	}

	return nil
}
