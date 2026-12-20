package config

import (
	"os"

	"github.com/pelletier/go-toml/v2"
)

func Parse(path string) (config, error) {
	f, err := os.Open(path)
	if err != nil {
		return config{}, err
	}

	var cfg config
	err = toml.NewDecoder(f).Decode(&cfg)
	if err != nil {
		return config{}, err
	}

	return cfg, nil
}
