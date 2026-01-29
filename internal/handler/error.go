package handler

import (
	"encoding/json"
	"net/http"
)

const (
	InternalServerErrorMsg = "internal server error"
	InvalidIDMsg           = "invalid id"
	InvalidDateMsg         = "invalid date"
	InvalidJSONMsg         = "invalid json"
)

type HTTPError struct {
	Code    int
	Message string
}

func WriteHTTPError(w http.ResponseWriter, code int, message string) {
	httpError := HTTPError{
		Code:    code,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(httpError)
}
