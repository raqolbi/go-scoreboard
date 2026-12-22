package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// errorResponse is the body of every error. Field is set when one field of the
// request was wrong, so a form can show the message next to it.
type errorResponse struct {
	Error string `json:"error"`
	Field string `json:"field,omitempty"`
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response: %v", err)
	}
}

func (s *Server) writeError(w http.ResponseWriter, status int, message, field string) {
	s.writeJSON(w, status, errorResponse{Error: message, Field: field})
}

// serverError logs the real error and sends the client only a general message:
// details like table names are useful to an attacker and useless to a player.
func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	s.writeError(w, http.StatusInternalServerError, "something went wrong on the server", "")
}
