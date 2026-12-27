package response

import (
	"fmt"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

func FromStr(message string) ErrorResponse {
	return ErrorResponse{message}
}

func InvalidParameter(name string, message string) ErrorResponse {
	if name == "" || message == "" {
		return UnknownError()
	}

	return ErrorResponse{fmt.Sprintf("Invalid '%s' parameter: %s", name, message)}
}

func UnknownError() ErrorResponse {
	return FromStr("Unknown error happened")
}
