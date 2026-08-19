package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetApiKey retrieves the API key from the request headers.
// Example:
// Authorization: Bearer <API_KEY>
func GetApiKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("no token found")
	}

	vals := strings.Split(val, " ")
	if len(vals) != 2 || vals[0] != "Bearer" {
		return "", errors.New("invalid token format")
	}

	return vals[1], nil
}
