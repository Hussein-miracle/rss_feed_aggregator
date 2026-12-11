package auth

import (
	"errors"
	"net/http"
	"strings"
)

// Authorization : ApiKey [insert apikey here]
func GetApiKey(headers http.Header) (string,error)  {
	val := headers.Get("Authorization")

	if val == "" {
		return "", errors.New("no authentication info found")
	}

	apiKey := strings.Split(val," ")

	if len(apiKey) != 2 {
		return  "",errors.New("malformed auth Header")
	}

	if apiKey[0] != "ApiKey" {
				return  "",errors.New("malformed first part of the auth header")
	}

	key := apiKey[1]

	return key,nil
}