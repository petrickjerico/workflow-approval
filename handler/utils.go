package handler

import (
	"encoding/json"
	"net/http"
	"workflow-approval/model"
)

func RespondWithJSON(w http.ResponseWriter, status int, payload interface{}, err *string) {
	response := model.Response{
		Success: err == nil,
		Data:    payload,
		Error:   err,
	}
	jsonResponse, _ := json.Marshal(response)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(jsonResponse)
}
