package api

import (
	"encoding/json"
	"net/http"
)

// errorResponse is the body of every error. Field is set when one field of the
// request was wrong, so a form can show the message next to it.
type errorResponse struct {
	Error     string `json:"error"`
	Field     string `json:"field,omitempty"`
	RequestID string `json:"requestId,omitempty"`
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.log.Error("write response", "error", err)
	}
}

func (s *Server) writeError(w http.ResponseWriter, r *http.Request, status int, message, field string) {
	s.writeJSON(w, status, errorResponse{Error: message, Field: field, RequestID: requestID(r.Context())})
}

// serverError logs the real error and sends the client only a general message:
// details like table names are useful to an attacker and useless to a player.
func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.ErrorContext(r.Context(), "request failed", "error", err, "requestId", requestID(r.Context()))
	s.writeError(w, r, http.StatusInternalServerError, "something went wrong on the server", "")
}
