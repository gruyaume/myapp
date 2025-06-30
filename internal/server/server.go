package server

import (
	"fmt"
	"html"
	"log"
	"net/http"
)

type Server struct {
	Port int
}

func NewServer(port int) *Server {
	return &Server{
		Port: port,
	}
}

func (s *Server) Start() error {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handleRequest(w, r)
	})

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", s.Port), nil))

	return nil
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request for %s", r.URL.Path)

	_, err := fmt.Fprintf(w, "MyApp, %q", html.EscapeString(r.URL.Path))
	if err != nil {
		log.Printf("Error writing response: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
