package handler

import (
	"currency-exchange/internal/response"
	"fmt"
	"net/http"
)

func UnknownResource(r *http.Request) (any, int) {
	message := fmt.Sprintf("Resource not found for URI: '%s'", r.RequestURI)
	return response.FromStr(message), http.StatusNotFound
}
