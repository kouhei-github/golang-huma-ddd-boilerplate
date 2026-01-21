package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func HttpRequest[T any](url, method string, body string, headers map[string]string) (T, error) {
	var zero T

	payload := strings.NewReader(body)
	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)
	if err != nil {
		return zero, err
	}
	for k, v := range headers {
		req.Header.Add(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()

	res, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}

	// If T is string, return as plain text
	if any(*new(T)) == "" {
		if _, ok := any(zero).(string); ok {
			return any(string(res)).(T), nil
		}
	}

	// Otherwise decode as JSON
	var result T
	if len(res) == 0 {
		return zero, nil
	}
	if err := json.Unmarshal(res, &result); err != nil {
		return zero, err
	}
	return result, nil
}
