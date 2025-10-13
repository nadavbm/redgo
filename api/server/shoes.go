package server

import (
	"encoding/json"
	"net/http"
)

func (s *Server) postShoes() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		s.Logger.Info("Server go request" + " method: " + r.Method + " uri: " + r.RequestURI)
		var data map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			s.Logger.Error("Failed to create new decoder", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := s.Broker.AddToStream(data); err != nil {
			s.Respoder.SendError(w, err)
		}
		s.Respoder.SendOK(w, data)
	}
}
