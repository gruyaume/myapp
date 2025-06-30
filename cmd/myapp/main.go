package main

import (
	"log"

	"github.com/gruyaume/myapp/internal/server"
)

const (
	Port = 8080
)

func main() {
	s := server.NewServer(Port)

	go func() {
		err := s.Start()
		if err != nil {
			panic(err)
		}
	}()

	log.Println("Server started on port 8080")

	select {}
}
