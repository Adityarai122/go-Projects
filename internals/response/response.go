package response

import (
	"encoding/json"
	"net/http"
)

type response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func createResponse(success bool, message string, data interface{}) *response {

	return &response{
		Success: success,
		Message: message,
		Data:    data,
	}
}
func SendResponse(w http.ResponseWriter, status int, data interface{},message string) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	response := createResponse(true,message,data)
	return json.NewEncoder(w).Encode(response)
}
