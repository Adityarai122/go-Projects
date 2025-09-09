package response

import (
	"encoding/json"
	"net/http"
)

type errorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

func sendErrorResponse(success bool, err error, message string) *errorResponse {
	return &errorResponse{
		Success: success,
		Error:   err.Error(),
		Message: message,
	}
}
func ErrorResponse(w http.ResponseWriter, status int, message string, err error) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	response := sendErrorResponse(false, err, message)
	return json.NewEncoder(w).Encode(response)
}