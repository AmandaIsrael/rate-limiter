package webserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type WebServer struct {
	Router chi.Router
	Port   string
}

func NewWebServer(port string) *WebServer {
	router := chi.NewRouter()
	router.Use(chimiddleware.Logger)
	router.Use(chimiddleware.Recoverer)
	return &WebServer{Router: router, Port: port}
}

func (s *WebServer) Use(mw func(http.Handler) http.Handler) {
	s.Router.Use(mw)
}

func (s *WebServer) Start() error {
	return http.ListenAndServe(s.Port, s.Router)
}
