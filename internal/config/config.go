package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

type ConfigYaml struct {
	Port int `yaml:"port"`
}

type Config struct {
	Port int
}

func Load(path string) (*Config, error) {
	yamlFile, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var configYaml ConfigYaml

	if err := yaml.Unmarshal(yamlFile, &configYaml); err != nil {
		return nil, err
	}

	return &Config{
		Port: configYaml.Port,
	}, nil
}

func (c *Config) Validate() error {
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d, must be between 1 and 65535", c.Port)
	}
	return nil
}
