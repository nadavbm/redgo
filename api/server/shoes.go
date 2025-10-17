package server

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

// postShoes add new shoes to redis via stream, save to db and return client http response
func (s *Server) postShoes() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		s.Logger.Info("Server go request" + " method: " + r.Method + " uri: " + r.RequestURI)
		var req map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.Logger.Error("Failed to create new decoder", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		uUid := uuid.NewString()
		req["uuid"] = uUid
		if err := s.Broker.AddToStream(req); err != nil {
			s.Respoder.SendError(w, err)
		}

		res, err := s.Broker.ReadFromStream(uUid)
		if err != nil {
			s.Respoder.SendError(w, err)
		}
		s.Respoder.SendOK(w, res)
	}
}
