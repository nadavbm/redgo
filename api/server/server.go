package server

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/nadavbm/redgo/api/logger"
	"github.com/nadavbm/redgo/api/rds"
	"github.com/nadavbm/redgo/api/wire"
)

type Server struct {
	Logger     *logger.Log
	HTTPServer *http.Server
	Mux        *http.ServeMux
	Broker     *rds.Broker
	Respoder   wire.Responder
}

// New creates an instance of Server
func New(logger *logger.Log, address string) *Server {
	responder := wire.Respond{
		Logger: logger,
	}
	server := &Server{
		Logger:   logger,
		Broker:   rds.NewBroker(),
		Respoder: responder,
	}
	router := server.getRouter()
	server.Mux = http.NewServeMux()
	server.Mux.Handle("/", router)
	server.HTTPServer = &http.Server{
		Addr:    address,
		Handler: router,
	}
	return server
}

// Run servers
func (s *Server) Run() error {
	s.Logger.Info("Start server in port 8080")
	if err := s.HTTPServer.ListenAndServe(); err != nil {
		s.Logger.Error("cannot run http server - listen and serve", err)
	}
	return nil
}

// getRouter get mux router
func (s *Server) getRouter() *mux.Router {
	router := mux.NewRouter()
	router.NotFoundHandler = notFound
	router.MethodNotAllowedHandler = methodNotAllowed

	//router.HandleFunc("/something", s.getSomething()).Methods("GET")
	router.HandleFunc("/shoes", s.postShoes()).Methods("POST")
	return router
}

var notFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("Not found")) //nolint:errcheck
})

var methodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusMethodNotAllowed)
	w.Write([]byte("Method not allowed")) //nolint:errcheck
})
