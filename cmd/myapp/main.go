package main

import (
	"flag"
	"log"

	"github.com/gruyaume/myapp/internal/config"
	"github.com/gruyaume/myapp/internal/server"
)

const (
	Port = 8080
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to the configuration file")
	flag.Parse()

	if *configPath == "" {
		log.Fatal("config file path must be provided")
	}

	config, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("could not load config: %v", err)
	}

	err = config.Validate()
	if err != nil {
		log.Fatalf("invalid config: %v", err)
	}

	s := server.NewServer(config.Port)

	go func() {
		err := s.Start()
		if err != nil {
			panic(err)
		}
	}()

	log.Println("Server started on port", config.Port)

	select {}
}
