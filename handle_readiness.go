package main

import (
	"net/http"
)


func handleReadiness(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, struct{}{})
}

func handleError(w http.ResponseWriter, r *http.Request) {
	errorResponse(w, http.StatusInternalServerError, "Internal Server Error")
}