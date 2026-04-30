package config

import (
	"github.com/caarlos0/env/v11"
	"sync"
)

var (
	instance *Config
	initErr  error
	once     sync.Once
)

type Config struct{}

func GetConfigInstance() (*Config, error) {
	once.Do(func() {
		instance = &Config{}
		initErr = env.Parse(instance)
		if initErr != nil {
			instance = nil
		}
	})

	return instance, initErr
}
