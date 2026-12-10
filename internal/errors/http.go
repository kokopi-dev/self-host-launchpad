package errors

import (
	"encoding/json"
	"errors"
	"net/http"
)

type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string {
	return e.Message
}

func BadRequest(message string) error { return &HTTPError{http.StatusBadRequest, message} }
func NotFound(message string) error   { return &HTTPError{http.StatusNotFound, message} }
func Conflict(message string) error   { return &HTTPError{http.StatusConflict, message} }

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func WriteHTTPError(w http.ResponseWriter, err error) {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		WriteJSON(w, httpErr.Status, map[string]string{"error": httpErr.Message})
		return
	}
	WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}
