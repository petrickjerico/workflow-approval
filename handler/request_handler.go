package handler

import (
	"net/http"
)

func RequestHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Request handled successfully"))
}
