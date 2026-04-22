package main

import (
	"encoding/json"
	"log"
	"net/http"
)
func errorResponse(w http.ResponseWriter, status int, message string) {

	if status > 499 {
		log.Printf("Server error: %s", message)
	}
	type errResponse struct {
		Error string `json:"error"`
	}
	jsonResponse(w,status,errResponse{
		Error: message,
	})
}
func jsonResponse(w http.ResponseWriter, status int, data interface{}) {

	dat ,err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(dat)
	// Encode the data to JSON and write it to the response
	// You can use json.NewEncoder(w).Encode(data) if you want to handle encoding errors
}